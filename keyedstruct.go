// Package keyedstruct defines an analysis.Analyzer that reports struct
// composite literals whose fields are given positionally (unkeyed)
// rather than by name.
//
// Use Analyzer for the default settings, or NewAnalyzer for an independently
// configured instance, with any go/analysis driver:
//
//	multichecker.Main(keyedstruct.Analyzer, otheranalyzer.Analyzer)
package keyedstruct

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Doc is the analyzer's documentation, shown by `keyedstruct -help` and
// embedded by golangci-lint.
const Doc = `report unkeyed (positional) struct literals

A struct composite literal may list its fields positionally:

	Point{1, 2}

or by name:

	Point{X: 1, Y: 2}

The positional form compiles today but silently breaks — or, worse,
silently changes meaning — the moment the struct gains, loses, or
reorders a field. The fieldalignment analyzer reorders struct definitions
for memory packing, so a positional literal is a latent bug. Keyed
literals are order-independent, so this analyzer flags the positional
form.

Unlike go vet's composites check, this reports literals of every struct
type, including anonymous structs and structs declared in the same
package, not only types imported from other packages. Single-field
structs are reported by default (see -min-fields), because a positional
Foo{x} becomes load-bearing the instant Foo gains a second field.`

// defaultMinFields is the -min-fields default. Reporting even single-field
// structs is deliberate: a positional Foo{x} becomes load-bearing the
// instant Foo gains a second field.
const defaultMinFields = 1

// Analyzer reports struct composite literals written with positional
// (unkeyed) fields, using the default settings. It carries a -min-fields
// flag for the standalone command; callers that need an independently
// configured instance (such as the golangci-lint plugin) use NewAnalyzer.
var Analyzer = NewAnalyzer(defaultMinFields)

// NewAnalyzer returns a keyedstruct analyzer that reports unkeyed literals
// of structs with at least minFields fields. A minFields below 1 is treated
// as the default, so a caller may forward an unset (zero) setting as-is.
//
// Each call builds a fresh analyzer whose -min-fields flag is bound to its
// own config, so distinct instances never share mutable state: the
// standalone command uses the package-level Analyzer, while the plugin
// builds one instance per configuration.
func NewAnalyzer(minFields int) *analysis.Analyzer {
	// Clamp a sub-default (including an unset zero) up to the default.
	minFields = max(minFields, defaultMinFields)
	c := &config{minFields: minFields}
	a := &analysis.Analyzer{
		Name:     "keyedstruct",
		Doc:      Doc,
		URL:      "https://github.com/ryanlelek/keyedstruct",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      c.run,
	}
	a.Flags.IntVar(&c.minFields, "min-fields", minFields,
		"minimum struct field count before an unkeyed literal is reported")
	return a
}

// config holds one analyzer instance's settings. The -min-fields flag writes
// to it and run reads from it, keeping each NewAnalyzer instance isolated.
type config struct {
	minFields int
}

func (c *config) run(pass *analysis.Pass) (any, error) {
	// Unkeyed literals in generated code are not the author's to fix, so
	// collect the generated files up front and skip nodes inside them.
	// ast.IsGenerated implements the https://go.dev/s/generatedcode marker
	// convention.
	generated := make(map[string]bool)
	for _, f := range pass.Files {
		if ast.IsGenerated(f) {
			if tf := pass.Fset.File(f.Pos()); tf != nil {
				generated[tf.Name()] = true
			}
		}
	}

	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, fmt.Errorf("keyedstruct: inspect.Analyzer result is %T, want *inspector.Inspector",
			pass.ResultOf[inspect.Analyzer])
	}
	for cl := range inspector.All[*ast.CompositeLit](insp) {
		c.checkLit(pass, generated, cl)
	}
	// keyedstruct declares no ResultType and produces no fact for later passes;
	// go/analysis rejects a non-nil result when ResultType is unset (see the
	// checker's result-type validation), so nil is the only valid result here.
	return nil, nil //nolint:nilnil // no ResultType: a nil result is the only valid one
}

// checkLit reports cl if it is an unkeyed struct composite literal that meets
// the configured -min-fields threshold. generated holds the names of
// generated files whose literals are skipped.
func (c *config) checkLit(pass *analysis.Pass, generated map[string]bool, cl *ast.CompositeLit) {
	if len(cl.Elts) == 0 {
		return // T{} has nothing positional to key
	}
	// Go requires a composite literal to be all-keyed or all-unkeyed,
	// so the first element decides for the whole literal.
	if _, keyed := cl.Elts[0].(*ast.KeyValueExpr); keyed {
		return
	}
	// Only pay for the position-to-file lookup when the package
	// actually contains generated files.
	if len(generated) != 0 {
		if tf := pass.Fset.File(cl.Lbrace); tf != nil && generated[tf.Name()] {
			return
		}
	}

	t := pass.TypesInfo.TypeOf(cl)
	if t == nil {
		return
	}
	// Inside []*T{...} or map[K]*T{...} an element may elide the &T;
	// its type is then *T, so unwrap one pointer before asking whether
	// the element is a struct.
	if ptr, ok := t.Underlying().(*types.Pointer); ok {
		t = ptr.Elem()
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return
	}
	if st.NumFields() < c.minFields {
		return
	}

	diag := analysis.Diagnostic{
		Pos: cl.Lbrace,
		Message: fmt.Sprintf("unkeyed %s literal (%d %s)",
			typeString(t), st.NumFields(), fieldsWord(st.NumFields())),
	}
	// Offer to rewrite the positional literal into keyed form,
	// applied by `keyedstruct -fix`.
	if fix, ok := nameFieldsFix(cl, st); ok {
		diag.SuggestedFixes = []analysis.SuggestedFix{fix}
	}
	pass.Report(diag)
}

// nameFieldsFix builds a suggested fix that rewrites a positional struct
// literal into keyed form by inserting "Field: " before each element. It
// returns ok=false when the rewrite cannot be expressed — currently only
// when a field is blank (_), which has no writable key. A positional
// literal that type-checks always names every field (Go forbids positional
// literals of imported structs that have unexported fields), so the fix is
// otherwise always valid, including for same-package unexported fields.
func nameFieldsFix(cl *ast.CompositeLit, st *types.Struct) (analysis.SuggestedFix, bool) {
	// A type-checked positional literal always lists exactly one element per
	// field, so this only guards against malformed input.
	if len(cl.Elts) != st.NumFields() {
		return analysis.SuggestedFix{}, false
	}
	edits := make([]analysis.TextEdit, 0, len(cl.Elts))
	for i, elt := range cl.Elts {
		name := st.Field(i).Name()
		if name == "_" {
			return analysis.SuggestedFix{}, false
		}
		edits = append(edits, analysis.TextEdit{
			Pos:     elt.Pos(),
			End:     elt.Pos(),
			NewText: []byte(name + ": "),
		})
	}
	return analysis.SuggestedFix{
		Message:   "Add field names to struct literal",
		TextEdits: edits,
	}, true
}

// typeString renders t using each type's short package name, so reports
// read "pkg.Type" rather than "full/import/path.Type". go/types never hands
// the qualifier a nil package (universe types such as error have none and
// are printed bare), so the method expression is the whole qualifier.
func typeString(t types.Type) string {
	return types.TypeString(t, (*types.Package).Name)
}

func fieldsWord(n int) string {
	if n == 1 {
		return "field"
	}
	return "fields"
}

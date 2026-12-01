package keyedstruct_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"github.com/ryanlelek/keyedstruct"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// minFieldsValue returns a's -min-fields flag value, failing the test if the
// flag is not registered.
func minFieldsValue(t *testing.T, a *analysis.Analyzer) string {
	t.Helper()
	f := a.Flags.Lookup("min-fields")
	if f == nil {
		t.Fatal("min-fields flag not registered")
		return ""
	}
	return f.Value.String()
}

// TestAnalyzer runs the analyzer over the testdata packages with default
// settings. Expected diagnostics are declared with `// want` comments, and
// the suggested fixes are checked against the *.go.golden files.
func TestAnalyzer(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), keyedstruct.Analyzer, goldenPackages...)
}

// goldenPackages are the testdata packages TestAnalyzer runs through
// analysistest.RunWithSuggestedFixes; each ships a .go.golden that differs
// from its source, so each is expected to yield at least one suggested fix.
var goldenPackages = []string{"basic", "anon", "funcbody", "generated", "importer", "edge"}

// TestGoldenPackagesProduceFixes is a structural backstop for a sharp edge in
// analysistest.RunWithSuggestedFixes (used by TestAnalyzer): it compares a
// package against its .golden file only when the analyzer emits at least one
// fix, and silently passes otherwise. So a regression that stopped producing
// fixes — as either negation of nameFieldsFix's guards does — would slip past
// the golden files. Reading the diagnostics directly makes fix *presence*
// checkable; the golden files then own fix *content*.
func TestGoldenPackagesProduceFixes(t *testing.T) {
	for _, res := range analysistest.Run(t, analysistest.TestData(), keyedstruct.Analyzer, goldenPackages...) {
		fixes := 0
		for _, d := range res.Diagnostics {
			fixes += len(d.SuggestedFixes)
		}
		if fixes == 0 {
			t.Errorf("package %q produced no suggested fixes, so its .golden file is never checked",
				res.Pass.Pkg.Name())
		}
	}
}

// TestBlankFieldSuppressesFix locks the documented carve-out: a positional
// literal of a struct with a blank (_) field is still reported but carries no
// suggested fix, because _ cannot be written as a key. Every other reported
// literal in the package must still carry a fix.
func TestBlankFieldSuppressesFix(t *testing.T) {
	res := analysistest.Run(t, analysistest.TestData(), keyedstruct.Analyzer, "edge")
	if len(res) != 1 {
		t.Fatalf("got %d results, want 1", len(res))
	}

	var noFix []string
	for _, d := range res[0].Diagnostics {
		if len(d.SuggestedFixes) == 0 {
			noFix = append(noFix, d.Message)
		}
	}
	if len(noFix) != 1 || !strings.Contains(noFix[0], "edge.Blank") {
		t.Errorf("diagnostics without a suggested fix = %q, want exactly the edge.Blank literal", noFix)
	}
}

// TestMinFields verifies that a higher min-fields raises the reporting
// threshold, so single-field structs stop being reported.
func TestMinFields(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), keyedstruct.NewAnalyzer(2), "minfields")
}

// TestNewAnalyzerClampsMinFields verifies that a min-fields below 1 is
// treated as the default, so a caller (such as the plugin) may forward an
// unset (zero) setting as-is.
func TestNewAnalyzerClampsMinFields(t *testing.T) {
	for _, in := range []int{0, -3} {
		if got := minFieldsValue(t, keyedstruct.NewAnalyzer(in)); got != "1" {
			t.Errorf("NewAnalyzer(%d) min-fields = %q, want 1 (default)", in, got)
		}
	}
	if got := minFieldsValue(t, keyedstruct.NewAnalyzer(4)); got != "4" {
		t.Errorf("NewAnalyzer(4) min-fields = %q, want 4", got)
	}
}

// runOnLiteral runs the analyzer over src with every composite literal's type
// set to typ (nil records no type), and returns what it reported. The pass is
// built by hand to reach states a type-checked package never produces, which
// is what the analyzer's guards are for.
func runOnLiteral(t *testing.T, src string, typ types.Type) []analysis.Diagnostic {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if typ != nil {
		ast.Inspect(f, func(n ast.Node) bool {
			if cl, ok := n.(*ast.CompositeLit); ok {
				info.Types[cl] = types.TypeAndValue{Type: typ}
			}
			return true
		})
	}
	var diags []analysis.Diagnostic
	pass := &analysis.Pass{
		Fset:      fset,
		Files:     []*ast.File{f},
		TypesInfo: info,
		ResultOf:  map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New([]*ast.File{f})},
		Report:    func(d analysis.Diagnostic) { diags = append(diags, d) },
	}
	if _, err := keyedstruct.Analyzer.Run(pass); err != nil {
		t.Fatalf("run: %v", err)
	}
	return diags
}

// TestUntypedLiteralIsSkipped pins that a literal the type checker recorded
// no type for is passed over rather than dereferenced.
func TestUntypedLiteralIsSkipped(t *testing.T) {
	if got := runOnLiteral(t, "package p\n\nvar _ = T{1}\n", nil); len(got) != 0 {
		t.Errorf("diagnostics = %v, want none for a literal with no recorded type", got)
	}
}

// TestElementCountMismatchIsReportedWithoutAFix pins nameFieldsFix's length
// guard: a literal whose element count differs from its struct's field count
// is still reported, but offers no rewrite, since naming its elements would
// index past the fields or leave some unnamed.
func TestElementCountMismatchIsReportedWithoutAFix(t *testing.T) {
	st := types.NewStruct([]*types.Var{
		types.NewField(token.NoPos, nil, "X", types.Typ[types.Int], false),
		types.NewField(token.NoPos, nil, "Y", types.Typ[types.Int], false),
	}, nil)
	got := runOnLiteral(t, "package p\n\nvar _ = T{1}\n", st)
	if len(got) != 1 || len(got[0].SuggestedFixes) != 0 {
		t.Errorf("diagnostics = %+v, want one with no suggested fix", got)
	}
}

// TestWrongInspectorResultIsAnError pins that a driver handing the analyzer
// something other than an *inspector.Inspector gets an error, not a panic.
func TestWrongInspectorResultIsAnError(t *testing.T) {
	pass := &analysis.Pass{
		Fset:     token.NewFileSet(),
		ResultOf: map[*analysis.Analyzer]any{inspect.Analyzer: "not an inspector"},
	}
	if _, err := keyedstruct.Analyzer.Run(pass); err == nil || !strings.Contains(err.Error(), "string") {
		t.Errorf("Run with a string inspect result: err = %v, want one naming the type it got", err)
	}
}

package plugin

import (
	"testing"

	"github.com/ryanlelek/keyedstruct"
	"golang.org/x/tools/go/analysis"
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

// buildMinFields runs New + BuildAnalyzers for the given settings and returns
// the resulting analyzer's -min-fields flag value, asserting the plugin
// yields exactly one analyzer named keyedstruct.
func buildMinFields(t *testing.T, conf any) string {
	t.Helper()
	p, err := New(conf)
	if err != nil {
		t.Fatal(err)
	}
	analyzers, err := p.BuildAnalyzers()
	if err != nil {
		t.Fatal(err)
	}
	if len(analyzers) != 1 || analyzers[0].Name != "keyedstruct" {
		t.Fatalf("BuildAnalyzers() = %v, want one analyzer named keyedstruct", analyzers)
	}
	return minFieldsValue(t, analyzers[0])
}

func TestNewDefault(t *testing.T) {
	p, err := New(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := p.GetLoadMode(); got != "typesinfo" {
		t.Errorf("GetLoadMode() = %q, want typesinfo", got)
	}
	if got := buildMinFields(t, nil); got != "1" {
		t.Errorf("min-fields = %q, want 1 (default)", got)
	}
}

func TestNewMinFields(t *testing.T) {
	if got := buildMinFields(t, map[string]any{"min-fields": 3}); got != "3" {
		t.Errorf("min-fields = %q, want 3", got)
	}
}

// TestNewMinFieldsBelowOne verifies that a non-positive setting — including
// the unset zero value — falls back to the analyzer default.
func TestNewMinFieldsBelowOne(t *testing.T) {
	for _, in := range []int{0, -5} {
		if got := buildMinFields(t, map[string]any{"min-fields": in}); got != "1" {
			t.Errorf("min-fields = %q for setting %d, want 1 (default)", got, in)
		}
	}
}

func TestNewUnknownSetting(t *testing.T) {
	if _, err := New(map[string]any{"no-such-setting": 1}); err == nil {
		t.Error("New() accepted an unknown setting, want error")
	}
}

// TestBuildAnalyzersIsolated verifies that BuildAnalyzers returns an
// independently configured analyzer without mutating the package-level
// keyedstruct.Analyzer singleton — the property the fresh-instance design
// guarantees.
func TestBuildAnalyzersIsolated(t *testing.T) {
	before := minFieldsValue(t, keyedstruct.Analyzer)
	if got := buildMinFields(t, map[string]any{"min-fields": 5}); got != "5" {
		t.Errorf("min-fields = %q, want 5", got)
	}
	if after := minFieldsValue(t, keyedstruct.Analyzer); after != before {
		t.Errorf("package Analyzer min-fields mutated: %q -> %q", before, after)
	}
}

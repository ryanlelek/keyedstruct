package version

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestRequested(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		args []string
		want bool
	}{
		{args: nil, want: false},
		{args: []string{"version"}, want: true},
		{args: []string{"-v"}, want: true},
		{args: []string{"--version"}, want: true},
		{args: []string{"-version"}, want: false},
		// Only a lone argument counts: a flag with a run behind it keeps its
		// meaning to the tool, and a root or site named "version" later in the
		// list is not a request either.
		{args: []string{"-v", "./..."}, want: false},
		{args: []string{"version", "./pkg"}, want: false},
		{args: []string{"./pkg", "version"}, want: false},
	} {
		if got := Requested(tc.args); got != tc.want {
			t.Errorf("Requested(%q) = %v, want %v", tc.args, got, tc.want)
		}
	}
}

func TestFromBuildInfo(t *testing.T) {
	t.Parallel()
	tagged := &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}}
	for _, tc := range []struct {
		bi   *debug.BuildInfo
		name string
		want string
		ok   bool
	}{
		{name: "no build info", bi: nil, ok: false, want: "dev"},
		{name: "build info not ok", bi: tagged, ok: false, want: "dev"},
		{name: "empty version", bi: &debug.BuildInfo{}, ok: true, want: "dev"},
		{name: "no vcs info", bi: &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, ok: true, want: "dev"},
		{name: "tagged", bi: tagged, ok: true, want: "v1.2.3"},
	} {
		if got := fromBuildInfo(tc.bi, tc.ok); got != tc.want {
			t.Errorf("%s: fromBuildInfo() = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestPrint(t *testing.T) {
	t.Parallel()
	var buf strings.Builder
	Print(&buf, "tool")
	if want := "tool " + String() + "\n"; buf.String() != want {
		t.Errorf("Print() wrote %q, want %q", buf.String(), want)
	}
	if String() == "" {
		t.Error("String() is empty")
	}
}

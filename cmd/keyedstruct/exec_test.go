package main

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runMainEnv makes the test binary run main instead of the tests, so a test
// can drive the real command, exit code included, as a child process.
const runMainEnv = "KEYEDSTRUCT_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMainEnv) == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// runMain runs the command in dir and returns its exit code and output.
//
// Under -cover the child writes its counters where go test collects the
// parent's, so what only the child reaches (the lint run, which always ends in
// os.Exit) still counts toward this package's coverage.
func runMain(t *testing.T, dir string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	cmd := exec.CommandContext(t.Context(), self, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), runMainEnv+"=1", "GOWORK=off")
	if f := flag.Lookup("test.gocoverdir"); f != nil && f.Value.String() != "" {
		cmd.Env = append(cmd.Env, "GOCOVERDIR="+f.Value.String())
	}
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err = cmd.Run()
	if err == nil {
		return 0, out.String(), errOut.String()
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("keyedstruct %v: %v", args, err)
	}
	return exitErr.ExitCode(), out.String(), errOut.String()
}

// module writes a one-file module into a temp dir and returns the dir.
func module(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.27\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestMain_Version(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, arg := range []string{"version", "-v", "--version"} {
		t.Run(arg, func(t *testing.T) {
			t.Parallel()
			code, stdout, stderr := runMain(t, dir, arg)
			if code != 0 || !strings.HasPrefix(stdout, "keyedstruct ") {
				t.Errorf("keyedstruct %s: exit %d, stdout %q, stderr %q; want 0 and the version", arg, code, stdout, stderr)
			}
		})
	}
}

// TestMain_Lints pins the exit codes the README documents, and that -v in
// front of a pattern still lints: it is the analysis framework's no-op flag,
// and printing the version there would exit 0 on code that has findings.
func TestMain_Lints(t *testing.T) {
	t.Parallel()
	const decl = "package p\n\ntype point struct{ x, y int }\n\n"
	dirty := module(t, decl+"var _ = point{1, 2}\n")
	clean := module(t, decl+"var _ = point{x: 1, y: 2}\n")
	const finding = "unkeyed p.point literal (2 fields)"
	for _, tc := range []struct {
		name     string
		dir      string
		want     string
		args     []string
		wantCode int
	}{
		{name: "findings exit 3", dir: dirty, args: []string{"./..."}, wantCode: 3, want: finding},
		{name: "-v with a pattern still lints", dir: dirty, args: []string{"-v", "./..."}, wantCode: 3, want: finding},
		{name: "clean exits 0", dir: clean, args: []string{"./..."}, wantCode: 0},
		{name: "no pattern is a usage error", dir: clean, args: nil, wantCode: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			code, _, stderr := runMain(t, tc.dir, tc.args...)
			if code != tc.wantCode || !strings.Contains(stderr, tc.want) {
				t.Errorf("keyedstruct %q: exit %d, stderr %q; want exit %d and %q", tc.args, code, stderr, tc.wantCode, tc.want)
			}
		})
	}
}

// Package version reports the module version a command was built from.
package version

import (
	"fmt"
	"io"
	"runtime/debug"
)

// Requested reports whether args is a version request: exactly one argument,
// "version", "-v" or "--version".
//
// Only a lone argument counts, so a version flag never swallows a real run.
// `tool -v ./...` keeps whatever -v means to the tool (a no-op flag, say)
// instead of printing a version and exiting 0, which a script would read as a
// clean run.
func Requested(args []string) bool {
	if len(args) != 1 {
		return false
	}
	switch args[0] {
	case "version", "-v", "--version":
		return true
	}
	return false
}

// Print writes "<name> <version>" to w.
func Print(w io.Writer, name string) {
	_, _ = fmt.Fprintln(w, name, String())
}

// String returns the module version the go command recorded at build time:
// the tag for `go install …@vX.Y.Z`, or a pseudo-version for a build from a
// checkout. A build with no version control information reports "dev".
func String() string {
	return fromBuildInfo(debug.ReadBuildInfo())
}

func fromBuildInfo(bi *debug.BuildInfo, ok bool) string {
	// The go command records "(devel)" when it has no version to stamp, such
	// as a build from a source archive.
	if ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

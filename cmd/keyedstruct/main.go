// Command keyedstruct reports struct composite literals written with
// positional (unkeyed) fields, e.g. Point{1, 2} instead of
// Point{X: 1, Y: 2}. Positional literals silently break — or worse,
// silently change meaning — when a struct gains, loses, or reorders a
// field (for example when the fieldalignment analyzer repacks it).
// Keyed literals are order-independent.
//
// It is a standard golang.org/x/tools/go/analysis checker, so it accepts
// the usual package patterns and flags:
//
//	keyedstruct ./...
//	keyedstruct -min-fields=2 ./...
//	go vet -vettool=$(which keyedstruct) ./...
//
// Unlike go vet's built-in composites check, it reports literals of every
// struct type — anonymous and same-package included — not only types
// imported from other packages.
package main

import (
	"os"

	"github.com/ryanlelek/keyedstruct"
	"github.com/ryanlelek/keyedstruct/internal/version"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	// Intercepted before singlechecker, which would otherwise read "version"
	// as a package pattern. Only a lone argument counts, so `keyedstruct -v
	// ./...` still lints (-v is the analysis framework's no-op flag), and the
	// framework's -V=full still answers `go vet -vettool`.
	if version.Requested(os.Args[1:]) {
		version.Print(os.Stdout, "keyedstruct")
		return
	}
	singlechecker.Main(keyedstruct.Analyzer)
}

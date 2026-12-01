# keyedstruct

A Go linter that reports **unkeyed (positional) struct literals**:

```go
Point{1, 2}        // reported
Point{X: 1, Y: 2}  // ok
```

A positional literal silently breaks, or silently changes meaning, when its
struct gains, loses or reorders a field, for example when
[`fieldalignment`](https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/fieldalignment)
repacks it. Keyed literals don't depend on field order.

## Why not `go vet`?

`go vet`'s `composites` check only reports struct types imported from other
packages. It skips anonymous and same-package structs, which are what table
tests use:

```go
[]struct{ name string; want int }{
    {"a", 1},   // go vet: silent.  keyedstruct: reported.
}
```

keyedstruct reports every struct type, including elided elements such as
`[]*T{{…}}`.

## Install

```sh
go install github.com/ryanlelek/keyedstruct/cmd/keyedstruct@latest
```

Requires Go 1.27 or newer, and runs on Linux, macOS and Windows. It prints
its version with `version`, `-v` or `--version` as the only argument.

## Usage

```sh
keyedstruct ./...                  # report
keyedstruct -fix ./...             # rewrite into keyed form in place
keyedstruct -min-fields=2 ./...    # ignore single-field structs
go vet -vettool=$(which keyedstruct) ./...
```

```
internal/config/config.go:42:19: unkeyed config.Options literal (4 fields)
```

- `-min-fields` (default `1`) is the fewest fields a reported struct has. The
  default includes single-field structs, because `Foo{x}` breaks as soon as
  `Foo` gains a second field.
- The standard [`go/analysis`](https://pkg.go.dev/golang.org/x/tools/go/analysis)
  flags (`-json`, `-c=N`, …) also work.
- Test files are checked and [generated files](https://go.dev/s/generatedcode)
  are skipped. Packages must type-check.
- `-fix` skips structs with a blank (`_`) field, which can't be written as a
  key.

Exit status: `0` clean, `1` load or usage error, `3` unkeyed literals found.
With `-fix`, literals that were rewritten don't count as found.

## As a library

The root package exports the analyzer for any
[`go/analysis`](https://pkg.go.dev/golang.org/x/tools/go/analysis) driver,
such as your own `multichecker`:

```go
import "github.com/ryanlelek/keyedstruct"

keyedstruct.Analyzer        // default settings
keyedstruct.NewAnalyzer(2)  // -min-fields=2
```

## golangci-lint

The `plugin` package is a golangci-lint
[module plugin](https://golangci-lint.run/plugins/module-plugins/). Add it to
`.custom-gcl.yml`:

```yaml
version: v2.15.0 # your golangci-lint version
plugins:
  - module: github.com/ryanlelek/keyedstruct
    import: github.com/ryanlelek/keyedstruct/plugin
    version: v0.1.0
```

Build with `golangci-lint custom`, then enable it in `.golangci.yml`:

```yaml
linters:
  enable:
    - keyedstruct
  settings:
    custom:
      keyedstruct:
        type: module
        settings:
          min-fields: 1
```

## Development

- `make check`: gofmt, `go mod tidy -diff`, `go vet` for Linux, macOS and
  Windows, golangci-lint, govulncheck
- `make coverage`: tests with the race detector; fails if a package drops
  below its floor in the Makefile
- `make fix`: key this repo's own literals

`make help` lists every target. Test cases live in `testdata/src/`, with
expected diagnostics in `// want` comments. Releases are `vX.Y.Z` tags.

## License

[MIT License](LICENSE) (c) Ryan Lelek

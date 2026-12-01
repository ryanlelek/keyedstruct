// Package plugin adapts the keyedstruct analyzer to golangci-lint's
// module plugin system, so it can be compiled into a custom golangci-lint
// binary. It is not needed for the standalone keyedstruct command or for
// `go vet -vettool`.
//
// See https://golangci-lint.run/plugins/module-plugins/. In brief, add a
// .custom-gcl.yml:
//
//	version: v2.15.0
//	plugins:
//	  - module: github.com/ryanlelek/keyedstruct
//	    import: github.com/ryanlelek/keyedstruct/plugin
//	    version: v0.1.0
//
// run `golangci-lint custom`, then enable the "keyedstruct" linter in
// .golangci.yml.
package plugin

import (
	"github.com/golangci/plugin-module-register/register"
	"github.com/ryanlelek/keyedstruct"
	"golang.org/x/tools/go/analysis"
)

func init() {
	register.Plugin("keyedstruct", New)
}

// Settings mirrors the linter's settings block in .golangci.yml.
type Settings struct {
	// MinFields is the minimum struct field count before an unkeyed
	// literal is reported. A value below 1 — including the unset zero
	// value — selects the analyzer default (1).
	MinFields int `json:"min-fields"`
}

// New builds the plugin from golangci-lint's decoded settings.
func New(conf any) (register.LinterPlugin, error) {
	s, err := register.DecodeSettings[Settings](conf)
	if err != nil {
		return nil, err
	}
	return &plugin{settings: s}, nil
}

type plugin struct {
	settings Settings
}

// BuildAnalyzers returns a keyedstruct analyzer configured from settings.
//
// Each call builds a fresh, independently configured instance via
// NewAnalyzer, so the plugin never mutates shared analyzer state — neither
// the package-level keyedstruct.Analyzer nor a prior call's instance.
func (p *plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{keyedstruct.NewAnalyzer(p.settings.MinFields)}, nil
}

// GetLoadMode reports that the analyzer needs full type information.
func (p *plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}

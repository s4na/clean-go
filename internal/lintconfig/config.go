// Package lintconfig translates a policy to a golangci-lint v2 configuration.
package lintconfig

import (
	"encoding/json"

	"github.com/s4na/clean-go/internal/policy"
)

type Output struct {
	Data    []byte
	Enabled bool
}

// Generate keeps project linters separate so their exclusions cannot
// suppress architectural checks, or vice versa.
func Generate(c policy.Config, hasProjectLint bool) (Output, error) {
	settings := map[string]any{}
	exclusions := map[string]any{"generated": "disable"}
	var enable []string
	if rules := Depguard(c); rules != nil {
		enable = append(enable, "depguard")
		settings["depguard"] = rules
	}
	forbidden, globals, rules := purity(c)
	if len(forbidden) != 0 {
		enable = append(enable, "forbidigo")
		settings["forbidigo"] = map[string]any{
			"analyze-types": true,
			"forbid":        forbidden,
		}
	}
	if globals {
		enable = append(enable, "gochecknoglobals")
	}
	if len(rules) != 0 {
		exclusions["rules"] = rules
	}
	standard := c.GeneralLint && !hasProjectLint
	linters := map[string]any{"default": "none", "exclusions": exclusions}
	if standard {
		linters["default"] = "standard"
	}
	if len(enable) > 0 {
		linters["enable"] = enable
		linters["settings"] = settings
	}
	run := map[string]any{
		"relative-path-mode":    "gomod",
		"tests":                 false,
		"modules-download-mode": "readonly",
	}
	if len(c.BuildTags) != 0 {
		run["build-tags"] = c.BuildTags
	}
	data, err := json.MarshalIndent(map[string]any{
		"version": "2",
		"run":     run,
		"linters": linters,
		"issues":  map[string]any{"max-issues-per-linter": 0, "max-same-issues": 0, "uniq-by-line": false},
	}, "", "  ")
	return Output{Data: data, Enabled: standard || len(enable) != 0}, err
}

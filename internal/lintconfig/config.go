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

// Generate builds the architecture rules. Set standard to include the
// standard golangci-lint linters in the same invocation.
func Generate(c policy.Config, standard bool) (Output, error) {
	return generate(c, standard, Depguard(c))
}

// VariantPurity uses the tags from the build environment. The graph already
// enforces imports, so no depguard or project linters are needed here.
func VariantPurity(c policy.Config) (Output, error) {
	c.BuildTags = nil
	return generate(c, false, nil)
}

func generate(c policy.Config, standard bool, imports map[string]any) (Output, error) {
	settings := map[string]any{}
	exclusions := map[string]any{"generated": "disable"}
	var enable []string
	if imports != nil {
		enable = append(enable, "depguard")
		settings["depguard"] = imports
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

// Package lintconfig translates a policy to a golangci-lint v2 configuration.
package lintconfig

import (
	"encoding/json"

	"github.com/s4na/clean-go/internal/policy"
)

func Generate(c policy.Config) ([]byte, error) {
	linters := map[string]any{
		"default":    "standard",
		"exclusions": map[string]any{"generated": "disable"},
	}
	if rules := Depguard(c); rules != nil {
		linters["enable"] = []string{"depguard"}
		linters["settings"] = map[string]any{"depguard": rules}
	}
	run := map[string]any{
		"relative-path-mode":    "gomod",
		"tests":                 false,
		"modules-download-mode": "readonly",
	}
	if len(c.BuildTags) != 0 {
		run["build-tags"] = c.BuildTags
	}
	return json.MarshalIndent(map[string]any{
		"version": "2",
		"run":     run,
		"linters": linters,
		"issues":  map[string]any{"max-issues-per-linter": 0, "max-same-issues": 0, "uniq-by-line": false},
	}, "", "  ")
}

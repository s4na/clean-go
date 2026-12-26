package lintconfig

import "encoding/json"

// Style builds the optional checks for production and test code separately
// from the architectural checks, which also inspect generated production code.
func Style(tags []string) ([]byte, error) {
	run := map[string]any{
		"relative-path-mode":    "gomod",
		"tests":                 true,
		"modules-download-mode": "readonly",
	}
	if len(tags) != 0 {
		run["build-tags"] = tags
	}
	settings := map[string]any{
		"govet": map[string]any{
			"disable-all": true,
			"enable": []string{
				"copylocks", "errorsas", "lostcancel", "printf", "testinggoroutine", "tests",
			},
		},
		"staticcheck": map[string]any{
			"checks": []string{"SA1012", "SA1032", "SA4006", "SA5000", "SA5001", "ST1012", "ST1019"},
		},
		"revive": map[string]any{
			"rules": []map[string]any{
				{"name": "context-as-argument"},
				// Check repeated package names (orders.OrdersLoad), without
				// requiring a doc comment on every exported declaration.
				{"name": "exported", "arguments": []string{
					"disable-checks-on-constants", "disable-checks-on-functions",
					"disable-checks-on-methods", "disable-checks-on-types", "disable-checks-on-variables",
				}},
			},
		},
	}
	exclusions := map[string]string{"generated": "strict"}
	return json.MarshalIndent(map[string]any{
		"version": "2",
		"run":     run,
		"linters": map[string]any{
			"default":    "none",
			"enable":     []string{"errcheck", "govet", "revive", "staticcheck"},
			"settings":   settings,
			"exclusions": exclusions,
		},
		"formatters": map[string]any{"enable": []string{"goimports"}, "exclusions": exclusions},
		"issues":     map[string]any{"max-issues-per-linter": 0, "max-same-issues": 0, "uniq-by-line": false},
	}, "", "  ")
}

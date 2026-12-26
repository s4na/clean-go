// Package lintconfig translates a policy to a golangci-lint v2 configuration.
package lintconfig

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"github.com/s4na/clean-go/internal/policy"
)

type Output struct {
	Data     []byte
	HasRules bool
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
	if paths := clockPaths(c); paths != "" {
		enable = append(enable, "forbidigo")
		settings["forbidigo"] = map[string]any{
			"analyze-types": true,
			"forbid": []map[string]string{{
				"pattern": `^time\.Now$`, "pkg": "^time$",
				"msg": "time.Now の代わりに時刻を引数で渡してください",
			}},
		}
		exclusions["rules"] = []map[string]any{{
			"linters": []string{"forbidigo"}, "path-except": paths,
		}}
	}
	linters := map[string]any{"default": "standard", "exclusions": exclusions}
	if len(enable) > 0 {
		linters["enable"] = enable
		linters["settings"] = settings
		if hasProjectLint {
			linters["default"] = "none"
		}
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
	return Output{Data: data, HasRules: len(enable) != 0}, err
}

func clockPaths(c policy.Config) string {
	var paths []string
	for _, layer := range c.Layers {
		if !slices.Contains(layer.Forbid, "time.Now") {
			continue
		}
		for _, dir := range layer.Dirs {
			if dir == "." {
				paths = append(paths, `[^/]+\.go$`)
			} else {
				paths = append(paths, regexp.QuoteMeta(dir)+"/")
			}
		}
	}
	if len(paths) == 0 {
		return ""
	}
	slices.Sort(paths)
	return "^(" + strings.Join(paths, "|") + ")"
}

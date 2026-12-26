package lintconfig

import (
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/s4na/clean-go/internal/policy"
)

// Each linter runs on the whole module. Scope its diagnostics to the
// configured directories, independently for each forbidden function.
func purity(c policy.Config) (forbid []map[string]string, globals bool, rules []map[string]any) {
	dirs := make(map[string][]string)
	var globalDirs []string
	for _, layer := range c.Layers {
		for _, id := range layer.Forbid {
			dirs[id] = append(dirs[id], layer.Dirs...)
		}
		if layer.ForbidGlobals {
			globalDirs = append(globalDirs, layer.Dirs...)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(dirs)) {
		pkg, name, _ := strings.Cut(id, ".")
		short := path.Base(pkg)
		if pkg == "math/rand/v2" {
			short = "rand"
		}
		msg := id + " is forbidden here. Pass the value or function from the caller."
		forbid = append(forbid, map[string]string{
			"pattern": "^" + regexp.QuoteMeta(short+"."+name) + "$",
			"pkg":     "^" + regexp.QuoteMeta(pkg) + "$",
			"msg":     msg,
		})
		// The diagnostic's identifier uses the source alias. Our message
		// carries the canonical identifier, even for rand and rand/v2.
		rules = append(rules, map[string]any{
			"linters":     []string{"forbidigo"},
			"text":        regexp.QuoteMeta(msg),
			"path-except": paths(dirs[id]),
		})
	}
	if len(globalDirs) != 0 {
		rules = append(rules, map[string]any{
			"linters":     []string{"gochecknoglobals"},
			"path-except": paths(globalDirs),
		})
	}
	return forbid, len(globalDirs) != 0, rules
}

func paths(dirs []string) string {
	slices.Sort(dirs)
	var patterns []string
	for _, dir := range slices.Compact(dirs) {
		if dir == "." {
			patterns = append(patterns, `[^/]+\.go$`)
		} else {
			patterns = append(patterns, regexp.QuoteMeta(dir)+"/")
		}
	}
	return "^(" + strings.Join(patterns, "|") + ")"
}

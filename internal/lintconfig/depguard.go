package lintconfig

import (
	"fmt"
	"maps"
	"path"
	"slices"

	"github.com/s4na/clean-go/internal/policy"
)

// Depguard returns nil when no import is forbidden. Enabling depguard with
// empty rules would trigger its built-in standard-library-only policy.
func Depguard(c policy.Config) map[string]any {
	names := slices.Sorted(maps.Keys(c.Layers))
	rules := make(map[string]any)
	for i, from := range names {
		layer := c.Layers[from]
		var deny []denial
		for _, to := range names {
			if from == to || slices.Contains(layer.Allow, to) {
				continue
			}
			desc := fmt.Sprintf("%s から %s への直接 import は禁止されています", from, to)
			for _, dir := range c.Layers[to].Dirs {
				deny = append(deny, denyImport(path.Join(c.Module, dir), dir != ".", desc)...)
			}
		}
		for _, pkg := range layer.DenyPackages {
			desc := fmt.Sprintf("%s から %s への依存は禁止されています", from, pkg)
			deny = append(deny, denyImport(pkg, true, desc)...)
		}
		if len(deny) == 0 {
			continue
		}
		var files []string
		for _, dir := range layer.Dirs {
			if dir == "." {
				files = append(files, "${base-path}/*.go")
			} else {
				files = append(files, "${base-path}/"+dir+"/**.go")
			}
		}
		// golangci-lint lowercases rule names and disallows dots in them.
		rules[fmt.Sprintf("layer-%d", i+1)] = map[string]any{"files": files, "deny": deny}
	}
	if len(rules) == 0 {
		return nil
	}
	return map[string]any{"rules": rules}
}

type denial struct {
	Pkg  string `json:"pkg"`
	Desc string `json:"desc"`
}

// depguard matches prefixes unless the pattern ends in $. Separate the
// exact package and its children to avoid matching siblings such as domain2.
func denyImport(pkg string, children bool, desc string) []denial {
	// depguard v2.3 strips double quotes but keeps backticks on raw imports.
	deny := []denial{{pkg + "$", desc}, {"`" + pkg + "`$", desc}}
	if children {
		deny = append(deny, denial{pkg + "/", desc}, denial{"`" + pkg + "/", desc})
	}
	return deny
}

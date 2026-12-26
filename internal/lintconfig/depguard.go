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
			if c.AllowsImport(from, to) {
				continue
			}
			desc := fmt.Sprintf("%s must not import %s directly", from, to)
			for _, dir := range c.Layers[to].Dirs {
				deny = append(deny, denyImport(path.Join(c.Module, dir), dir != ".", desc)...)
			}
			for _, dir := range c.Layers[to].ExactDirs {
				deny = append(deny, denyImport(path.Join(c.Module, dir), false, desc)...)
			}
		}
		for _, pkg := range layer.DenyPackages {
			desc := fmt.Sprintf("%s must not depend on %s", from, pkg)
			deny = append(deny, denyImport(pkg, true, desc)...)
		}
		for _, pkg := range layer.DenyExactPackages {
			desc := fmt.Sprintf("%s must not depend on %s", from, pkg)
			deny = append(deny, denyImport(pkg, false, desc)...)
		}
		if len(deny) == 0 {
			continue
		}
		var files []string
		for _, dir := range layer.Dirs {
			files = append(files, goFiles(dir))
		}
		for _, dir := range layer.ExactDirs {
			files = append(files, path.Join("${base-path}", dir, "*.go"))
		}
		// golangci-lint lowercases rule names and disallows dots in them.
		rules[fmt.Sprintf("layer-%d", i+1)] = map[string]any{"files": files, "deny": deny}
	}
	addFeatureRules(rules, c)
	if len(rules) == 0 {
		return nil
	}
	return map[string]any{"rules": rules}
}

type denial struct {
	Pkg  string `json:"pkg"`
	Desc string `json:"desc"`
}

func goFiles(dir string) string {
	if dir == "." {
		return "${base-path}/*.go"
	}
	return "${base-path}/" + dir + "/**.go"
}

// depguard v2.3 strips double quotes but keeps backticks on raw imports.
func exactImport(pkg string) []string {
	return []string{pkg + "$", "`" + pkg + "`$"}
}

func denyChildren(pkg, desc string) []denial {
	return []denial{{pkg + "/", desc}, {"`" + pkg + "/", desc}}
}

// Separate the exact package and its children to avoid matching siblings.
func denyImport(pkg string, children bool, desc string) []denial {
	var deny []denial
	for _, exact := range exactImport(pkg) {
		deny = append(deny, denial{exact, desc})
	}
	if children {
		deny = append(deny, denyChildren(pkg, desc)...)
	}
	return deny
}

package lintconfig

import (
	"fmt"
	"maps"
	"path"
	"slices"

	"github.com/s4na/clean-go/internal/policy"
)

// A separate rule per target feature applies to every source outside it,
// including shared code and composition roots. An allow here must never
// override a layer denial, so layer rules remain independent.
func addFeatureRules(rules map[string]any, c policy.Config) {
	for i, name := range slices.Sorted(maps.Keys(c.Features)) {
		f := c.Features[name]
		files := []string{"${base-path}/**.go"}
		desc := fmt.Sprintf("use a public package of the %s feature", name)
		var deny []denial
		for _, dir := range f.Dirs {
			files = append(files, "!"+goFiles(dir))
			pkg := path.Join(c.Module, dir)
			// Exact allow and deny of the same package would tie in depguard.
			if slices.Contains(f.Public, dir) {
				if dir != "." {
					deny = append(deny, denyChildren(pkg, desc)...)
				}
			} else {
				deny = append(deny, denyImport(pkg, dir != ".", desc)...)
			}
		}
		if len(deny) == 0 {
			continue
		}
		var allow []string
		for _, dir := range f.Public {
			allow = append(allow, exactImport(path.Join(c.Module, dir))...)
		}
		rule := map[string]any{"files": files, "deny": deny}
		if len(allow) != 0 {
			// Lax mode permits unrelated imports and more specific exceptions.
			rule["list-mode"] = "lax"
			rule["allow"] = allow
		}
		rules[fmt.Sprintf("feature-%d", i+1)] = rule
	}
}

package packages

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/s4na/clean-go/internal/policy"
)

type Violation struct {
	Rule string
	Path []string
}

func (v Violation) String() string {
	if strings.HasPrefix(v.Rule, "features.") {
		return fmt.Sprintf("%s: %s\n  Use a public package when importing from outside the feature.", v.Rule, strings.Join(v.Path, " → "))
	}
	if strings.Contains(v.Rule, ".denyExactPackages[") {
		return fmt.Sprintf("%s: %s\n  Replace the last import in this path or use a version that no longer depends on the forbidden package.", v.Rule, strings.Join(v.Path, " → "))
	}
	return fmt.Sprintf("%s: %s\n  For example, define an interface in the consumer and inject its implementation from cmd.",
		v.Rule, strings.Join(v.Path, " → "))
}

// Violations examines actual imports, including dependencies outside the
// module. A single reverse search serves every source with the same ban.
func (g *Graph) Violations(c policy.Config) []Violation {
	reverse := make(map[string][]string)
	for pkg, imports := range g.Imports {
		for _, dep := range imports {
			reverse[dep] = append(reverse[dep], pkg)
		}
	}
	sources := slices.Sorted(maps.Keys(g.Layers))
	result := g.featureViolations(c, sources)
	// depguard inspects literals. Go also resolves escape sequences and
	// imports from packages outside the ./... roots.
	for _, from := range sources {
		for _, to := range g.Imports[from] {
			if target, local := g.Layers[to]; local && !c.AllowsImport(g.Layers[from], target) {
				result = append(result, Violation{
					Rule: fmt.Sprintf("layers.%s.allow", g.Layers[from]),
					Path: []string{from, to},
				})
			}
		}
	}
	for _, layer := range slices.Sorted(maps.Keys(c.Layers)) {
		rules := c.Layers[layer]
		check := func(key, target string, matches func(string) bool) {
			dist := g.distances(reverse, matches)
			for _, from := range sources {
				if g.Layers[from] != layer {
					continue
				}
				path := g.shortest(from, dist)
				// A direct ban on another layer is already covered by allow.
				if len(path) > 2 || (len(path) == 2 && key != "denyLayers") {
					result = append(result, Violation{
						Rule: fmt.Sprintf("layers.%s.%s[%s]", layer, key, target),
						Path: path,
					})
				}
			}
		}
		for _, target := range slices.Compact(slices.Sorted(slices.Values(rules.DenyLayers))) {
			check("denyLayers", target, func(pkg string) bool { return g.Layers[pkg] == target })
		}
		for _, target := range slices.Compact(slices.Sorted(slices.Values(rules.DenyPackages))) {
			check("denyPackages", target, func(pkg string) bool { return pkg == target || strings.HasPrefix(pkg, target+"/") })
		}
		for _, target := range slices.Compact(slices.Sorted(slices.Values(rules.DenyExactPackages))) {
			check("denyExactPackages", target, func(pkg string) bool { return pkg == target })
		}
	}
	return result
}

func (g *Graph) distances(reverse map[string][]string, matches func(string) bool) map[string]int {
	dist := make(map[string]int)
	var queue []string
	for pkg := range g.Imports {
		if matches(pkg) {
			queue = append(queue, pkg)
			dist[pkg] = 0
		}
	}
	for i := 0; i < len(queue); i++ {
		pkg := queue[i]
		for _, from := range reverse[pkg] {
			if _, seen := dist[from]; !seen {
				dist[from] = dist[pkg] + 1
				queue = append(queue, from)
			}
		}
	}
	return dist
}

// Start with an actual edge, even if the source itself matches a package
// prefix. Load sorts imports, so ties always favor the first path.
func (g *Graph) shortest(from string, dist map[string]int) []string {
	var path []string
	for {
		next := ""
		for _, dep := range g.Imports[from] {
			if d, ok := dist[dep]; ok && (next == "" || d < dist[next]) {
				next = dep
			}
		}
		if next == "" {
			return nil
		}
		path = append(path, from)
		if dist[next] == 0 {
			return append(path, next)
		}
		from = next
	}
}

package packages

import (
	"fmt"
	"slices"
	"strings"

	"github.com/s4na/clean-go/internal/policy"
)

// A source without a feature is outside every feature. Only local targets
// have owners, and private packages remain usable within their own feature.
func (g *Graph) featureViolations(c policy.Config, sources []string) []Violation {
	if len(c.Features) == 0 {
		return nil
	}
	owner := make(map[string]string)
	private := make(map[string]bool)
	for _, pkg := range sources {
		dir := strings.TrimPrefix(pkg, c.Module+"/")
		if pkg == c.Module {
			dir = "."
		}
		// Validation rejects overlapping roots, so there is at most one match.
		for name, f := range c.Features {
			if f.Owns(dir) {
				owner[pkg] = name
				private[pkg] = !slices.Contains(f.Public, dir)
				break
			}
		}
	}
	var result []Violation
	for _, from := range sources {
		for _, to := range g.Imports[from] {
			if private[to] && owner[from] != owner[to] {
				result = append(result, Violation{
					Rule: fmt.Sprintf("features.%s.public", owner[to]),
					Path: []string{from, to},
				})
			}
		}
	}
	return result
}

package policy

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ValidateDesign checks the permissions themselves, independent of the imports
// currently present in the module.
func (c Config) ValidateDesign() error {
	allowed := make(map[string][]string, len(c.Layers))
	for name, layer := range c.Layers {
		allowed[name] = slices.Sorted(slices.Values(layer.Allow))
	}

	for _, start := range slices.Sorted(maps.Keys(c.Layers)) {
		denied := make(map[string]bool)
		for _, target := range c.Layers[start].DenyLayers {
			denied[target] = true
		}
		if denied[start] {
			return fmt.Errorf("layers.%s.denyLayers cannot forbid imports within the same layer", start)
		}

		// Breadth-first search with sorted neighbors selects one reproducible
		// shortest path. A cycle is detected from a layer on that cycle.
		prev := map[string]string{start: ""}
		queue := []string{start}
		for i := 0; i < len(queue); i++ {
			from := queue[i]
			for _, to := range allowed[from] {
				if from == to {
					continue
				}
				if denied[to] {
					return fmt.Errorf("layers.%s.denyLayers conflicts with allowed path: %s", start, layerPath(prev, from, to))
				}
				if to == start {
					return fmt.Errorf("cycle in allowed layers: %s", layerPath(prev, from, to))
				}
				if _, seen := prev[to]; !seen {
					prev[to] = from
					queue = append(queue, to)
				}
			}
		}
	}
	return nil
}

func layerPath(prev map[string]string, from, to string) string {
	path := []string{to}
	for at := from; at != ""; at = prev[at] {
		path = append(path, at)
	}
	slices.Reverse(path)
	return strings.Join(path, " → ")
}

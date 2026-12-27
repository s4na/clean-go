// Command proofs checks the Go implementation against Lean's executable
// specifications. It is a developer command, separate from clean-go.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/s4na/clean-go/internal/diagnostic"
	"github.com/s4na/clean-go/internal/packages"
	"github.com/s4na/clean-go/internal/policy"
)

func main() {
	for _, spec := range []struct {
		command string
		count   int
		result  func(int) string
	}{
		{"proofs/Design.lean", 64, design},
		{"proofs/Shortest.lean", 4096, shortest},
		{"proofs/Shortest.lean variants", 64, variants},
	} {
		args := append([]string{"-DwarningAsError=true", "--run"}, strings.Fields(spec.command)...)
		cmd := exec.Command("lean", args...)
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			fmt.Fprintln(os.Stderr, spec.command, err)
			os.Exit(1)
		}
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		if len(lines) != spec.count {
			fmt.Fprintf(os.Stderr, "%s: got %d rows, expected %d\n", spec.command, len(lines), spec.count)
			os.Exit(1)
		}
		for i, line := range lines {
			if got := spec.result(i); got != line {
				fmt.Fprintf(os.Stderr, "%s graph %d: Lean %q, Go %q\n", spec.command, i, line, got)
				os.Exit(1)
			}
		}
		fmt.Printf("%s: %d graphs agree\n", spec.command, len(lines))
	}
}

// Vertices are in specification order. Bit zero is the first off-diagonal
// element, and self-edges do not consume a bit.
func edges(vertices []string, mask int) map[string][]string {
	adj := map[string][]string{}
	for _, from := range vertices {
		adj[from] = nil
		for _, to := range vertices {
			if from == to {
				continue
			}
			if mask&1 != 0 {
				adj[from] = append(adj[from], to)
			}
			mask >>= 1
		}
	}
	return adj
}

func design(mask int) string {
	c := policy.Config{Layers: map[string]policy.Layer{}}
	for name, allow := range edges([]string{"domain", "shared", "infra"}, mask) {
		c.Layers[name] = policy.Layer{Allow: allow}
	}
	without := c.ValidateDesign() == nil
	d := c.Layers["domain"]
	d.DenyLayers = []string{"infra"}
	c.Layers["domain"] = d
	return fmt.Sprintf("%d %t %t", mask, without, c.ValidateDesign() == nil)
}

func shortest(mask int) string {
	g := packages.Graph{
		Imports: edges([]string{"0", "1", "2", "3"}, mask),
		Layers:  map[string]string{"0": "source"},
	}
	c := policy.Config{Layers: map[string]policy.Layer{"source": {DenyPackages: []string{"3"}}}}
	recursive := shortestResult(mask, g, c)
	// Adding a leaf named "3/v3" cannot change any route to "3".
	// The exact ban must agree with Lean even when the leaf is closer.
	g.Imports["0"] = append(g.Imports["0"], "3/v3")
	g.Imports["3/v3"] = nil
	c.Layers["source"] = policy.Layer{DenyExactPackages: []string{"3"}}
	if exact := shortestResult(mask, g, c); exact != recursive {
		return fmt.Sprintf("denyPackages %q, denyExactPackages %q", recursive, exact)
	}
	return recursive
}

func shortestResult(mask int, g packages.Graph, c policy.Config) string {
	violations := g.Violations(c)
	if len(violations) == 0 {
		return fmt.Sprintf("%d -1 -1", mask)
	}
	if len(violations) != 1 {
		return fmt.Sprintf("unexpected violations %v", violations)
	}
	path := violations[0].Path
	if len(path) < 2 || path[0] != "0" || path[len(path)-1] != "3" {
		return fmt.Sprintf("invalid path %v", path)
	}
	for i := 1; i < len(path); i++ {
		if !slices.Contains(g.Imports[path[i-1]], path[i]) {
			return fmt.Sprintf("nonexistent edge in %v", path)
		}
	}
	return fmt.Sprintf("%d %d %s", mask, len(path)-1, path[1])
}

// Each build contributes two possible imports and one type finding.
// Keep the graph and the reported type independent, as in allClear.
func variants(mask int) string {
	c := policy.Config{Layers: map[string]policy.Layer{"source": {DenyPackages: []string{"2"}}}}
	var results packages.Results
	for i, build := range []string{"", "second"} {
		bits := mask >> (3 * i)
		g := packages.Graph{Layers: map[string]string{"0": "source"}, Imports: map[string][]string{"0": nil, "1": nil, "2": nil}}
		if bits&1 != 0 {
			g.Imports["0"] = []string{"1"}
		}
		if bits&2 != 0 {
			g.Imports["1"] = []string{"2"}
		}
		if bits&4 != 0 {
			g.Findings = []diagnostic.Finding{{Rule: "layers.source.denyTypes[2]"}}
		}
		results.Add(c, &g, build)
	}
	return fmt.Sprintf("%d %t", mask, len(results.Findings)+len(results.Violations) == 0)
}

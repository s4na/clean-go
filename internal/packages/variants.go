package packages

import (
	"encoding/json/v2"
	"fmt"
	"os/exec"
	"slices"

	"github.com/s4na/clean-go/internal/diagnostic"
	"github.com/s4na/clean-go/internal/policy"
)

// Results retains only diagnostics, never edges or type information from
// another build. The active build keeps its existing baseline keys.
type Results struct {
	Findings   []diagnostic.Finding
	Violations []Violation
}

// Add evaluates paths before combining results. The build suffix on the
// rule identifies both file and path diagnostics in the baseline.
func (r *Results) Add(c policy.Config, g *Graph, build string) {
	suffix := ""
	if build != "" {
		suffix = " (" + build + ")"
	}
	for _, f := range g.Findings {
		f.Rule += suffix
		r.Findings = append(r.Findings, f)
	}
	for _, v := range g.Violations(c) {
		v.Rule += suffix
		r.Violations = append(r.Violations, v)
	}
}

// CheckBuilds runs sequentially so only one graph needs to fit in memory.
func CheckBuilds(c policy.Config, env []string) (Results, error) {
	if len(c.BuildVariants) != 0 {
		if err := checkPlatforms(c.BuildVariants, env); err != nil {
			return Results{}, err
		}
	}
	g, err := Load(c, env)
	if err != nil {
		return Results{}, err
	}
	var results Results
	results.Add(c, g, "")
	for _, v := range c.BuildVariants {
		cgo := "0"
		if v.Cgo {
			cgo = "1"
		}
		buildEnv := append(slices.Clip(env), "GOOS="+v.GOOS, "GOARCH="+v.GOARCH, "CGO_ENABLED="+cgo)
		c.BuildTags = v.BuildTags
		// Even an empty -tags= must override tags inherited via GOFLAGS.
		graph, err := load(c, buildEnv, true)
		if err != nil {
			return Results{}, fmt.Errorf("build %s: %w", v, err)
		}
		results.Add(c, graph, v.String())
	}
	return results, nil
}

// Without -export, go list can succeed even for a nonexistent platform.
func checkPlatforms(variants []policy.BuildVariant, env []string) error {
	cmd := exec.Command("go", "tool", "dist", "list", "-json")
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("go tool dist list: %w", err)
	}
	var targets []struct {
		GOOS, GOARCH string
		CgoSupported bool
	}
	if err := json.Unmarshal(out, &targets); err != nil {
		return fmt.Errorf("decode go tool dist list: %w", err)
	}
	for i, v := range variants {
		supported := false
		for _, t := range targets {
			if v.GOOS == t.GOOS && v.GOARCH == t.GOARCH && (!v.Cgo || t.CgoSupported) {
				supported = true
				break
			}
		}
		if !supported {
			return fmt.Errorf("buildVariants[%d]: unsupported build %s; check go tool dist list -json", i, v)
		}
	}
	return nil
}

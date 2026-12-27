package packages

import (
	"encoding/json/v2"
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"github.com/s4na/clean-go/internal/diagnostic"
	"github.com/s4na/clean-go/internal/policy"
)

// Results records diagnostics and builds needing a lint pass, never edges
// or type information. The active build keeps its existing baseline keys.
type Results struct {
	Findings     []diagnostic.Finding
	Violations   []Violation
	PurityBuilds []policy.BuildVariant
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
	if err := checkPlatforms(c.BuildVariants, env); err != nil {
		return Results{}, err
	}
	g, err := Load(c, env)
	if err != nil {
		return Results{}, err
	}
	var results Results
	results.Add(c, g, "")
	// BuildEnv supplies the complete selection, including empty tags.
	c.BuildTags = nil
	for _, v := range c.BuildVariants {
		graph, err := Load(c, BuildEnv(env, v))
		if err != nil {
			return Results{}, fmt.Errorf("build %s: %w", v, err)
		}
		results.Add(c, graph, v.String())
		if graph.needsPurity(c) {
			results.PurityBuilds = append(results.PurityBuilds, v)
		}
	}
	return results, nil
}

// A reference to a forbidden package function requires a direct import.
// Global declarations need no imports, but still require a selected package.
func (g *Graph) needsPurity(c policy.Config) bool {
	for pkg, layer := range g.Layers {
		rules := c.Layers[layer]
		if rules.ForbidGlobals {
			return true
		}
		for _, id := range rules.Forbid {
			path, _, _ := strings.Cut(id, ".")
			if _, ok := slices.BinarySearch(g.Imports[pkg], path); ok {
				return true
			}
		}
	}
	return false
}

// BuildEnv keeps go list and golangci-lint on the same files. The final
// -tags overrides inherited tags without losing moduleEnv's private modfile.
func BuildEnv(env []string, v policy.BuildVariant) []string {
	cgo := "0"
	if v.Cgo {
		cgo = "1"
	}
	flags := "GOFLAGS="
	for _, item := range slices.Backward(env) {
		if strings.HasPrefix(item, "GOFLAGS=") {
			flags = item
			break
		}
	}
	return append(slices.Clip(env), "GOOS="+v.GOOS, "GOARCH="+v.GOARCH, "CGO_ENABLED="+cgo,
		flags+" -tags="+strings.Join(v.BuildTags, ","))
}

// Without -export, go list can succeed even for a nonexistent platform.
func checkPlatforms(variants []policy.BuildVariant, env []string) error {
	active := exec.Command("go", "env", "-json", "GOOS", "GOARCH", "CGO_ENABLED")
	active.Env = env
	data, err := active.Output()
	if err != nil {
		return fmt.Errorf("go env: %w", err)
	}
	// Preserve whitespace: GOARCH="amd64 " does not select _amd64.go.
	var values struct {
		GOOS, GOARCH string
		Cgo          string `json:"CGO_ENABLED"`
	}
	if err := json.Unmarshal(data, &values); err != nil {
		return fmt.Errorf("decode go env output: %w", err)
	}
	if values.Cgo != "0" && values.Cgo != "1" {
		return fmt.Errorf("unexpected CGO_ENABLED value %q from go env", values.Cgo)
	}
	current := policy.BuildVariant{GOOS: values.GOOS, GOARCH: values.GOARCH, Cgo: values.Cgo == "1"}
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
	supported := func(v policy.BuildVariant) bool {
		for _, t := range targets {
			if v.GOOS == t.GOOS && v.GOARCH == t.GOARCH && (!v.Cgo || t.CgoSupported) {
				return true
			}
		}
		return false
	}
	if !supported(current) {
		return fmt.Errorf("unsupported active build %q/%q cgo=%t; check go tool dist list -json", current.GOOS, current.GOARCH, current.Cgo)
	}
	for i, v := range variants {
		if !supported(v) {
			return fmt.Errorf("buildVariants[%d]: unsupported build %s; check go tool dist list -json", i, v)
		}
	}
	return nil
}

// Package packages loads the Go import graph and assigns layers to local packages.
package packages

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os/exec"
	"slices"
	"strings"

	"github.com/s4na/clean-go/internal/diagnostic"
	"github.com/s4na/clean-go/internal/policy"
)

type listedPackage struct {
	ImportPath, Dir, Export                     string
	Imports, GoFiles, CgoFiles, CompiledGoFiles []string
	Module                                      struct {
		Path string
		Main bool
	}
}

type Graph struct {
	Findings []diagnostic.Finding
	Imports  map[string][]string // Sorted direct imports, including external dependencies.
	Layers   map[string]string   // Only packages in the target module.
}

// Load uses the same build tags and environment as the lint run.
func Load(c policy.Config, env []string) (*Graph, error) {
	args := []string{"list", "-deps"}
	fields := "ImportPath,Imports,Module,GoFiles,CgoFiles"
	needsTypes, needsTags := c.NeedsTypes(), c.NeedsTags()
	var files map[string]listedPackage
	if needsTypes || needsTags {
		fields += ",Dir"
		files = make(map[string]listedPackage)
	}
	if needsTypes {
		fields += ",Export,CompiledGoFiles"
		args = append(args, "-compiled", "-export")
	}
	args = append(args, "-json="+fields)
	if len(c.BuildTags) != 0 {
		args = append(args, "-tags="+strings.Join(c.BuildTags, ","))
	}
	cmd := exec.Command("go", append(args, "./...")...)
	cmd.Env = env
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok && len(exit.Stderr) != 0 {
			// With -export, compiler errors may include source literals.
			if needsTypes {
				return nil, fmt.Errorf("go list: cannot load type information; run go list -deps -compiled -export ./... with the same build settings: %w", err)
			}
			return nil, fmt.Errorf("go list: %s", strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("go list: %w", err)
	}

	g := &Graph{Imports: make(map[string][]string), Layers: make(map[string]string)}
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p listedPackage
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decode go list output: %w", err)
		}
		// ./... may list packages consisting entirely of test files.
		if len(p.GoFiles)+len(p.CgoFiles) == 0 {
			continue
		}
		slices.Sort(p.Imports)
		g.Imports[p.ImportPath] = p.Imports
		// Module membership includes explicitly imported packages under
		// testdata, but excludes nested modules sharing our path prefix.
		local := p.Module.Main && p.Module.Path == c.Module
		if needsTypes || (local && needsTags) {
			files[p.ImportPath] = p
		}
		if local {
			g.Layers[p.ImportPath] = ""
		}
	}
	if len(g.Layers) == 0 {
		return nil, errors.New("go list: no non-test packages in this module; check build tags and platform")
	}
	// go list can succeed if a package imports a test-only directory.
	// The cgo pseudo-package C is the only import with no package to load.
	for _, pkg := range slices.Sorted(maps.Keys(g.Imports)) {
		for _, dep := range g.Imports[pkg] {
			if _, ok := g.Imports[dep]; !ok && dep != "C" {
				return nil, fmt.Errorf("go list: %s imports %s without buildable Go files", pkg, dep)
			}
		}
	}

	if err := g.assignLayers(c); err != nil {
		return nil, err
	}
	if files != nil {
		if err := g.inspect(c, files, env); err != nil {
			return nil, err
		}
	}
	return g, nil
}

func (g *Graph) assignLayers(c policy.Config) error {
	names := slices.Sorted(maps.Keys(c.Layers))
	var issues []error
	for _, pkg := range slices.Sorted(maps.Keys(g.Layers)) {
		dir := packageDir(pkg, c.Module)
		var matches []string
		for _, name := range names {
			if c.Layers[name].Owns(dir) {
				matches = append(matches, name)
			}
		}
		switch len(matches) {
		case 0:
			issues = append(issues, fmt.Errorf("%s: no matching layer; add its directory to dirs or exactDirs in %s", pkg, policy.Filename))
		case 1:
			g.Layers[pkg] = matches[0]
		default:
			issues = append(issues, fmt.Errorf("%s: multiple matching layers (%s); check dirs and exactDirs in %s", pkg, strings.Join(matches, ", "), policy.Filename))
		}
	}
	return errors.Join(issues...)
}

// packageDir maps a package in the main module to a configuration path.
func packageDir(pkg, module string) string {
	if pkg == module {
		return "."
	}
	return strings.TrimPrefix(pkg, module+"/")
}

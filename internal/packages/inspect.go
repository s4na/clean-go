package packages

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/s4na/clean-go/internal/policy"
)

type Finding struct {
	At           token.Position
	Rule, Detail string
}

func (f Finding) String() string {
	return fmt.Sprintf("%s: %s: %s", f.At, f.Rule, f.Detail)
}

// Read dependencies from this build's export files, including replaced
// modules. No GOPATH lookups, downloads or guessed import aliases.
func (g *Graph) inspect(c policy.Config, files map[string]listedPackage, env []string) error {
	cmd := exec.Command("go", "env", "GOARCH")
	cmd.Env = env
	arch, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("go env GOARCH: %w", err)
	}
	sizes := types.SizesFor("gc", strings.TrimSpace(string(arch)))
	if sizes == nil {
		return fmt.Errorf("unsupported GOARCH %q", strings.TrimSpace(string(arch)))
	}
	construction := false
	for _, layer := range c.Layers {
		construction = construction || len(layer.ConstructIn) > 0
	}
	set := token.NewFileSet()
	conf := types.Config{
		Sizes:            sizes,
		IgnoreFuncBodies: !construction,
		Importer: importer.ForCompiler(set, "gc", func(name string) (io.ReadCloser, error) {
			file := files[name].Export
			if file == "" {
				return nil, fmt.Errorf("missing export data for %s", name)
			}
			return os.Open(file)
		}),
	}
	for _, pkg := range slices.Sorted(maps.Keys(g.Layers)) {
		layer := g.Layers[pkg]
		if !construction && len(c.Layers[layer].DenyTypes) == 0 && !c.Layers[layer].LocalInterfaces {
			continue
		}
		p := files[pkg]
		var sources []*ast.File
		for _, file := range p.CompiledGoFiles {
			if !filepath.IsAbs(file) {
				file = filepath.Join(p.Dir, file)
			}
			src, err := parser.ParseFile(set, file, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			sources = append(sources, src)
		}
		if len(sources) == 0 {
			return fmt.Errorf("%s: no compiled Go files", pkg)
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
		if _, err := conf.Check(pkg, set, sources, info); err != nil {
			return fmt.Errorf("check types in %s: %w", pkg, err)
		}
		add := func(pos token.Pos, rule, detail string) {
			at := set.PositionFor(pos, true)
			at.Filename = filepath.ToSlash(filepath.Join(strings.TrimPrefix(strings.TrimPrefix(pkg, c.Module), "/"), filepath.Base(at.Filename)))
			g.Findings = append(g.Findings, Finding{at, rule, detail})
		}
		for _, src := range sources {
			g.inspectContracts(c, pkg, src, info, add)
			if construction {
				g.inspectConstruction(c, layer, src, info, add)
			}
		}
	}
	return nil
}

type report func(token.Pos, string, string)

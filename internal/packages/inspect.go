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
func typeConfig(set *token.FileSet, files map[string]listedPackage, env []string) (*types.Config, error) {
	cmd := exec.Command("go", "env", "GOARCH")
	cmd.Env = env
	arch, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go env GOARCH: %w", err)
	}
	sizes := types.SizesFor("gc", strings.TrimSpace(string(arch)))
	if sizes == nil {
		return nil, fmt.Errorf("unsupported GOARCH %q", strings.TrimSpace(string(arch)))
	}
	return &types.Config{
		Sizes: sizes,
		Importer: importer.ForCompiler(set, "gc", func(name string) (io.ReadCloser, error) {
			file := files[name].Export
			if file == "" {
				return nil, fmt.Errorf("missing export data for %s", name)
			}
			return os.Open(file)
		}),
	}, nil
}

func (g *Graph) inspect(c policy.Config, files map[string]listedPackage, env []string) error {
	set := token.NewFileSet()
	var conf *types.Config
	if c.NeedsTypes() {
		var err error
		conf, err = typeConfig(set, files, env)
		if err != nil {
			return err
		}
	}
	construction := false
	for _, layer := range c.Layers {
		construction = construction || len(layer.ConstructIn) > 0
	}
	for _, pkg := range slices.Sorted(maps.Keys(g.Layers)) {
		layer := g.Layers[pkg]
		rules := c.Layers[layer]
		checkTypes := construction || rules.ChecksTypes()
		if !checkTypes && len(rules.DenyStructTags) == 0 {
			continue
		}
		dir := packageDir(pkg, c.Module)
		p := files[pkg]
		add := func(pos token.Pos, rule, detail string) {
			// Baselines read physical lines. Only compiler-generated
			// files outside this directory need cgo's line mappings.
			at := set.PositionFor(pos, false)
			if filepath.Dir(at.Filename) != p.Dir {
				at = set.PositionFor(pos, true)
			}
			at.Filename = filepath.ToSlash(filepath.Join(dir, filepath.Base(at.Filename)))
			g.Findings = append(g.Findings, Finding{at, rule, detail})
		}
		sources, err := p.parseSources(set, layer, rules.DenyStructTags, checkTypes, add)
		if err != nil {
			return err
		}
		if !checkTypes {
			continue
		}
		if len(sources) == 0 {
			return fmt.Errorf("%s: no compiled Go files", pkg)
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
		conf.IgnoreFuncBodies = !construction && !rules.NarrowInterfaces
		if rules.NarrowInterfaces {
			info.Defs = make(map[*ast.Ident]types.Object)
			info.Selections = make(map[*ast.SelectorExpr]*types.Selection)
		}
		if _, err := conf.Check(pkg, set, sources, info); err != nil {
			return fmt.Errorf("check types in %s: %w", pkg, err)
		}
		for _, src := range sources {
			g.inspectContracts(c, pkg, src, info, add)
			if rules.NarrowInterfaces {
				g.inspectNarrowInterfaces(layer, src, info, add)
			}
			if construction {
				g.inspectConstruction(c, layer, src, info, add)
			}
		}
	}
	return nil
}

type report func(token.Pos, string, string)

// parseSources reads original files for tags and compiler inputs for type
// checks. They can differ for cgo. Reuse the tree when the two paths match.
func (p listedPackage) parseSources(set *token.FileSet, layer string, keys []string, checkTypes bool, add report) ([]*ast.File, error) {
	var parsed map[string]*ast.File
	if checkTypes && len(keys) != 0 {
		parsed = make(map[string]*ast.File)
	}
	read := func(name string) (*ast.File, error) {
		if !filepath.IsAbs(name) {
			name = filepath.Join(p.Dir, name)
		}
		if file := parsed[name]; file != nil {
			return file, nil
		}
		file, err := parser.ParseFile(set, name, nil, parser.SkipObjectResolution)
		if parsed != nil {
			parsed[name] = file
		}
		return file, err
	}
	if len(keys) != 0 {
		for _, name := range slices.Concat(p.GoFiles, p.CgoFiles) {
			src, err := read(name)
			if err != nil {
				return nil, err
			}
			inspectStructTags(layer, keys, src, add)
		}
	}
	if !checkTypes {
		return nil, nil
	}
	var sources []*ast.File
	for _, name := range p.CompiledGoFiles {
		src, err := read(name)
		if err != nil {
			return nil, err
		}
		sources = append(sources, src)
	}
	return sources, nil
}

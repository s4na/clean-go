// Package source checks Go files independently of platform and build tags.
package source

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/s4na/clean-go/internal/diagnostic"
	"github.com/s4na/clean-go/internal/policy"
)

// ReasonCheck is supplied by the CLI only when comment checks are available.
type ReasonCheck func(*ast.File, []string, func(token.Pos, string))

// Check covers all build variants so a permission used only by a
// different platform is not reported as stale. The import graph and type
// checks still use the files selected by go list.
func Check(c policy.Config, inspectReasons ReasonCheck) ([]diagnostic.Finding, error) {
	if c.Source == nil {
		return nil, nil
	}
	if len(c.Source.RequireReasons) != 0 && inspectReasons == nil {
		return nil, errors.New("source.requireReasons needs the directive checker")
	}
	var findings []diagnostic.Finding
	root, err := os.OpenRoot(".")
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	rules := c.Source
	unused := make(map[edge]bool)
	for from, targets := range rules.Packages {
		for _, to := range targets {
			unused[edge{from, to}] = true
		}
	}
	exceptions := make(map[string]bool)
	for _, name := range rules.SQLExceptions {
		exceptions[name] = false
	}

	err = walkGoFiles(root, func(name string) error {
		test := strings.HasSuffix(name, "_test.go")
		dir := path.Dir(name)
		pkg, inside := relativeName(rules.PackageRoot, dir)
		sql := !test && len(rules.SQLLayers) != 0 && !slices.ContainsFunc(rules.SQLLayers, func(layer string) bool {
			return c.Layers[layer].Owns(dir)
		})
		checkImports := !test && inside && !slices.Contains(rules.OpenPackages, pkg)
		mode, needed := parseMode(checkImports, sql, len(rules.RequireReasons) > 0)
		if !needed {
			return nil
		}
		data, err := root.ReadFile(name)
		if err != nil {
			return err
		}
		set := token.NewFileSet()
		file, err := parser.ParseFile(set, name, data, mode)
		if err != nil {
			return parseFailure(name, set, err)
		}
		add := func(pos token.Pos, rule, detail string) {
			findings = append(findings, diagnostic.Finding{At: set.PositionFor(pos, false), Rule: rule, Detail: detail})
		}
		if checkImports {
			checkEdges(file, c, pkg, unused, add)
		}
		if sql {
			inspectSQL(file, func(pos token.Pos) {
				if _, excepted := exceptions[name]; excepted {
					exceptions[name] = true
					return
				}
				add(pos, "source.sqlLayers", "move the SQL statement to an allowed layer")
			})
		}
		if len(rules.RequireReasons) > 0 {
			inspectReasons(file, rules.RequireReasons, func(pos token.Pos, directive string) {
				add(pos, "source.requireReasons", "add a reason after // for "+directive)
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	for _, from := range slices.Sorted(maps.Keys(rules.Packages)) {
		for _, to := range rules.Packages[from] {
			if unused[edge{from, to}] {
				findings = append(findings, diagnostic.Finding{Rule: "source.packages.unused", Detail: "remove unused dependency: " + from + " → " + to})
			}
		}
	}
	for _, file := range rules.SQLExceptions {
		if !exceptions[file] {
			findings = append(findings, diagnostic.Finding{Rule: "source.sqlExceptions.unused", Detail: "remove unused SQL exception: " + file})
		}
	}
	return findings, nil
}

// Parser errors can quote source text and follow //line directives. Each
// file has its own set, so map the error offset back to the physical file.
func parseFailure(name string, set *token.FileSet, err error) error {
	at := token.Position{Filename: name}
	if list, ok := errors.AsType[scanner.ErrorList](err); ok && len(list) > 0 {
		set.Iterate(func(file *token.File) bool {
			at = file.PositionFor(file.Pos(list[0].Pos.Offset), false)
			return false
		})
	}
	return fmt.Errorf("%s: cannot parse Go source", at)
}

type edge struct{ from, to string }

// parseMode avoids reading irrelevant files or parsing bodies for import checks.
func parseMode(imports, sql, reasons bool) (parser.Mode, bool) {
	switch {
	case reasons:
		return parser.SkipObjectResolution | parser.ParseComments, true
	case sql:
		return parser.SkipObjectResolution, true
	case imports:
		return parser.SkipObjectResolution | parser.ImportsOnly, true
	default:
		return 0, false
	}
}

func relativeName(root, name string) (string, bool) {
	switch root {
	case "":
		return "", false
	case ".":
		return name, true
	}
	if root == name {
		return ".", true
	}
	return strings.CutPrefix(name, root+"/")
}

func checkEdges(file *ast.File, c policy.Config, from string, unused map[edge]bool, add func(token.Pos, string, string)) {
	allowed, ok := c.Source.Packages[from]
	if !ok {
		add(file.Package, "source.packages", "unclassified package: "+from)
		return
	}
	root := path.Join(c.Module, c.Source.PackageRoot)
	for _, spec := range file.Imports {
		value, _ := strconv.Unquote(spec.Path.Value)
		to, inside := relativeName(root, value)
		if !inside {
			continue
		}
		if !slices.Contains(allowed, to) {
			add(spec.Pos(), "source.packages", "unexpected dependency: "+from+" → "+strconv.QuoteToGraphic(to))
			continue
		}
		delete(unused, edge{from, to})
	}
}

func walkGoFiles(root *os.Root, visit func(string) error) error {
	return fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || name == "." {
			return err
		}
		if entry.IsDir() {
			base := entry.Name()
			if strings.HasPrefix(base, ".") || base == "vendor" || base == "dist" || base == "node_modules" {
				return fs.SkipDir
			}
			if _, err := root.Lstat(path.Join(name, "go.mod")); err == nil {
				return fs.SkipDir
			} else if !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return nil
		}
		base := entry.Name()
		if strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_") ||
			!strings.HasSuffix(base, ".go") || !entry.Type().IsRegular() {
			return nil
		}
		return visit(name)
	})
}

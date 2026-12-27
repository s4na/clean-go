package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"

	"github.com/s4na/clean-go/internal/baseline"
	"github.com/s4na/clean-go/internal/diagnostic"
)

// A report is only collected for "baseline" and "check --baseline".
// An empty path means the user requested a snapshot on stdout.
type report struct {
	path     string
	issues   []baseline.Issue
	messages []string
	files    map[string]map[int]string
}

func (r *report) add(issue baseline.Issue, message string) {
	r.issues = append(r.issues, issue)
	r.messages = append(r.messages, message)
}

func (r *report) finish(module string) (int, error) {
	if r.path == "" {
		data, err := baseline.Encode(module, r.issues)
		if err != nil {
			return 0, err
		}
		_, err = os.Stdout.Write(data)
		return 0, err
	}
	data, err := os.ReadFile(r.path)
	if err != nil {
		return 0, err
	}
	fresh, resolved, err := baseline.Compare(module, data, r.issues)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", r.path, err)
	}
	for _, index := range fresh {
		fmt.Fprintln(os.Stderr, r.messages[index])
	}
	fmt.Fprintf(os.Stderr, "baseline: %d new, %d known, %d resolved\n", len(fresh), len(r.issues)-len(fresh), resolved)
	if len(fresh) > 0 {
		return 1, nil
	}
	return 0, nil
}

// Use the enclosing declaration to distinguish identical lines in different
// functions. Cache only files with findings. Never persist the source.
func sourceSites(name string) (map[int]string, error) {
	root, err := os.OpenRoot(".")
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	src, err := root.ReadFile(name)
	if err != nil {
		return nil, err
	}
	sites := map[int]string{}
	for i, line := range strings.Split(string(src), "\n") {
		sites[i+1] = line
	}
	if filepath.Ext(name) != ".go" {
		return sites, nil
	}
	set := token.NewFileSet()
	file, err := diagnostic.ParseFile(set, name, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	for _, decl := range file.Decls {
		f, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		owner := f.Name.Name
		if f.Recv != nil && len(f.Recv.List) > 0 {
			owner = types.ExprString(f.Recv.List[0].Type) + "." + owner
		}
		start := set.PositionFor(f.Pos(), false).Line
		end := set.PositionFor(f.End(), false).Line
		for line := start; line <= end; line++ {
			sites[line] = owner + "\n" + sites[line]
		}
	}
	return sites, nil
}

func (r *report) at(pos token.Position, rule, detail string) error {
	if filepath.IsAbs(pos.Filename) {
		dir, err := os.Getwd()
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(dir, pos.Filename)
		if err != nil {
			return err
		}
		pos.Filename = relative
	}
	if !filepath.IsLocal(pos.Filename) {
		return fmt.Errorf("cannot baseline a diagnostic outside this module: %s", pos)
	}
	pos.Filename = filepath.ToSlash(filepath.Clean(pos.Filename))
	if r.files == nil {
		r.files = make(map[string]map[int]string)
	}
	if r.files[pos.Filename] == nil {
		lines, err := sourceSites(pos.Filename)
		if err != nil {
			return fmt.Errorf("read baseline source %s: %w", pos, err)
		}
		r.files[pos.Filename] = lines
	}
	source, ok := r.files[pos.Filename][pos.Line]
	if !ok {
		return fmt.Errorf("missing baseline source at %s", pos)
	}
	r.add(baseline.Issue{Rule: rule, File: pos.Filename, Detail: detail, Source: source}, fmt.Sprintf("%s: %s (%s)", pos, detail, rule))
	return nil
}

// Variant runs use JSON even without a baseline, so every finding can
// carry the same build label and type errors cannot count as violations.
func (r *report) lintJSON(data []byte, found bool, build string) error {
	var result struct {
		Issues []struct {
			FromLinter, Text string
			Pos              token.Position
		}
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return fmt.Errorf("golangci-lint JSON: %w", err)
	}
	if result.Issues == nil || found != (len(result.Issues) > 0) {
		return errors.New("golangci-lint JSON does not match exit status")
	}
	for _, issue := range result.Issues {
		if issue.FromLinter == "typecheck" {
			// Compiler messages can quote source literals, including SQL.
			return fmt.Errorf("typecheck: %s: run go build ./... with the same build settings to see compiler errors", issue.Pos)
		}
		if build != "" && (!issue.Pos.IsValid() || issue.Pos.Filename == "" || issue.Text == "" ||
			(issue.FromLinter != "forbidigo" && issue.FromLinter != "gochecknoglobals")) {
			return errors.New("unexpected or incomplete diagnostic from the build variant linters")
		}
		rule := issue.FromLinter
		if build != "" {
			rule += " (" + build + ")"
		}
		if r == nil {
			fmt.Fprintln(os.Stderr, diagnostic.Finding{At: issue.Pos, Rule: rule, Detail: issue.Text})
			continue
		}
		if err := r.at(issue.Pos, rule, issue.Text); err != nil {
			return err
		}
	}
	return nil
}

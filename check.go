package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/s4na/clean-go/internal/baseline"
	"github.com/s4na/clean-go/internal/lintconfig"
	"github.com/s4na/clean-go/internal/packages"
	"github.com/s4na/clean-go/internal/policy"
	"github.com/s4na/clean-go/internal/source"
)

const lintVersion = "2.16.0"

func check(c policy.Config, generated lintconfig.Output, project string, snapshot *report) (int, error) {
	if err := requireLint(); err != nil {
		return 0, err
	}
	tmp, err := os.MkdirTemp("", "clean-go-*")
	if err != nil {
		return 0, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	env, err := moduleEnv(tmp)
	if err != nil {
		return 0, err
	}
	results, err := packages.CheckBuilds(c, env)
	if err != nil {
		return 0, errors.New(strings.ReplaceAll(err.Error(), tmp, "<clean-go>"))
	}
	extra, err := source.Check(c, reasonCheck())
	if err != nil {
		return 0, fmt.Errorf("source checks: %w", err)
	}
	findings := append(results.Findings, extra...)
	code, err := runLinters(c, generated, project, env, tmp, snapshot, results.PurityBuilds)
	if err != nil {
		return 0, err
	}
	if snapshot != nil {
		for _, f := range findings {
			if !f.At.IsValid() {
				snapshot.add(baseline.Issue{Rule: f.Rule, Detail: f.Detail}, f.String())
				continue
			}
			if err := snapshot.at(f.At, f.Rule, f.Detail); err != nil {
				return 0, err
			}
		}
		for _, v := range results.Violations {
			snapshot.add(baseline.Issue{Rule: v.Rule, Detail: strings.Join(v.Path, " → ")}, v.String())
		}
		return snapshot.finish(c.Module)
	}
	for _, f := range findings {
		fmt.Fprintln(os.Stderr, f)
		code = 1
	}
	for _, v := range results.Violations {
		fmt.Fprintln(os.Stderr, v)
		code = 1
	}
	return code, nil
}

func runLinters(c policy.Config, generated lintconfig.Output, project string, env []string, tmp string, snapshot *report, variants []policy.BuildVariant) (int, error) {
	var code int
	run := func(file string, data []byte, tags []string) error {
		if data != nil {
			file = filepath.Join(tmp, file)
			if err := os.WriteFile(file, data, 0600); err != nil {
				return err
			}
		}
		status, err := lint(file, env, tmp, tags, snapshot, "")
		code = max(code, status)
		return err
	}
	if generated.Enabled {
		if err := run("lint.json", generated.Data, nil); err != nil {
			return 0, err
		}
	}
	if project != "" {
		if err := run(project, nil, c.BuildTags); err != nil {
			return 0, err
		}
	}
	if c.GoogleStyle {
		data, err := styleConfig(c.BuildTags)
		if err != nil {
			return 0, err
		}
		if err := run("style.json", data, nil); err != nil {
			return 0, err
		}
	}
	if len(variants) > 0 {
		purity, err := lintconfig.VariantPurity(c)
		if err != nil {
			return 0, err
		}
		file := filepath.Join(tmp, "purity.json")
		if err := os.WriteFile(file, purity.Data, 0600); err != nil {
			return 0, err
		}
		for _, v := range variants {
			status, err := lint(file, packages.BuildEnv(env, v), tmp, nil, snapshot, v.String())
			if err != nil {
				return 0, fmt.Errorf("build %s: %w", v, err)
			}
			code = max(code, status)
		}
	}
	return code, nil
}

func requireLint() error {
	out, err := exec.Command("golangci-lint", "version", "--short").Output()
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("install golangci-lint v%s and add it to PATH", lintVersion)
	}
	if err != nil {
		return fmt.Errorf("golangci-lint version: %w", err)
	}
	if got := strings.TrimSpace(string(out)); strings.TrimPrefix(got, "v") != lintVersion {
		return fmt.Errorf("unsupported golangci-lint %q; use v%s", got, lintVersion)
	}
	return nil
}

func lint(file string, env []string, tmp string, tags []string, snapshot *report, build string) (int, error) {
	// Reserve a distinct status for findings. A tool failure may also exit 1.
	args := []string{"run", "-c", file, "--fix=false", "--modules-download-mode=readonly",
		"--issues-exit-code=42", "--show-stats=false", "--color=never"}
	output := "text"
	if snapshot != nil || build != "" {
		output = "json"
	}
	if snapshot != nil {
		args = append(args, "--max-issues-per-linter=0", "--max-same-issues=0", "--uniq-by-line=false",
			"--new=false", "--new-from-rev=", "--new-from-merge-base=", "--new-from-patch=", "--whole-files=false",
			"--path-mode=abs", "--path-prefix=")
	}
	// A configured report destination could itself be a project file.
	for _, format := range []string{"text", "json", "tab", "html", "checkstyle", "code-climate", "junit-xml", "teamcity", "sarif"} {
		dest := ""
		if format == output {
			dest = "stdout"
		}
		args = append(args, "--output."+format+".path="+dest)
	}
	if len(tags) != 0 {
		args = append(args, "--build-tags="+strings.Join(tags, ","))
	}
	cmd := exec.Command("golangci-lint", append(args, "./...")...)
	cmd.Env = env
	var diagnostics bytes.Buffer
	cmd.Stderr = &diagnostics
	out, err := cmd.Output()
	clean := func(data []byte) string { return strings.ReplaceAll(string(data), tmp, "<clean-go>") }
	fmt.Fprint(os.Stderr, clean(diagnostics.Bytes()))
	if output == "text" {
		fmt.Fprint(os.Stderr, clean(out))
	}
	if exit, ok := errors.AsType[*exec.ExitError](err); err != nil && (!ok || exit.ExitCode() != 42) {
		return 0, fmt.Errorf("golangci-lint run: %w", err)
	}
	if output == "json" {
		if parseErr := snapshot.lintJSON(out, err != nil, build); parseErr != nil {
			return 0, parseErr
		}
		if snapshot != nil {
			return 0, nil
		}
	}
	if err != nil {
		return 1, nil
	}
	return 0, nil
}

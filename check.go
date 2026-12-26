package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/s4na/clean-go/internal/lintconfig"
	"github.com/s4na/clean-go/internal/policy"
)

const lintVersion = "2.16.0"

func check(c policy.Config) (int, error) {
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
	data, err := lintconfig.Generate(c)
	if err != nil {
		return 0, err
	}
	file := filepath.Join(tmp, "lint.json")
	if err := os.WriteFile(file, data, 0600); err != nil {
		return 0, err
	}
	return lint(file, env, tmp)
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

func lint(file string, env []string, tmp string) (int, error) {
	// Reserve a distinct status for findings. A tool failure may also exit 1.
	cmd := exec.Command("golangci-lint", "run", "-c", file, "--fix=false",
		"--issues-exit-code=42", "--show-stats=false", "--color=never", "./...")
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	fmt.Fprint(os.Stderr, strings.ReplaceAll(string(out), tmp, "<clean-go>"))
	if err == nil {
		return 0, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 42 {
		return 1, nil
	}
	return 0, fmt.Errorf("golangci-lint run: %w", err)
}

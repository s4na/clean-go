// Command clean-go checks layer dependencies in a single Go module.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/s4na/clean-go/internal/lintconfig"
	"github.com/s4na/clean-go/internal/policy"
)

const usage = "usage: clean-go init | config [--style] | baseline | check [--baseline FILE] | version | --version"

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "clean-go:", err)
		os.Exit(2)
	}
	os.Exit(code)
}

func run(args []string) (int, error) {
	style := len(args) == 2 && args[0] == "config" && args[1] == "--style"
	var snapshot *report
	switch {
	case len(args) == 1 && args[0] == "baseline":
		snapshot = &report{}
	case len(args) == 3 && args[0] == "check" && args[1] == "--baseline" && args[2] != "":
		snapshot = &report{path: args[2]}
	case len(args) != 1 && !style:
		return 0, errors.New(usage)
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Println(usage)
		return 0, nil
	case "version", "--version":
		version := "(devel)"
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
			version = info.Main.Version
		}
		fmt.Println("clean-go", version)
		return 0, nil
	case "init", "config", "check", "baseline":
	default:
		return 0, errors.New(usage)
	}
	module, err := modulePath()
	if err != nil {
		return 0, err
	}
	if args[0] == "init" {
		return 0, initialize(module)
	}
	data, err := os.ReadFile(policy.Filename)
	if err != nil {
		return 0, fmt.Errorf("%w (run clean-go init to create it)", err)
	}
	c, err := policy.Parse(data, module)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", policy.Filename, err)
	}
	if err := validateExtras(c); err != nil {
		return 0, err
	}
	if style {
		data, err := styleConfig(c.BuildTags)
		if err != nil {
			return 0, err
		}
		_, err = os.Stdout.Write(append(data, '\n'))
		return 0, err
	}
	project, standard, err := selectProject(c.GeneralLint)
	if err != nil {
		return 0, err
	}
	generated, err := lintconfig.Generate(c, standard)
	if err != nil {
		return 0, err
	}
	if args[0] == "config" {
		_, err = os.Stdout.Write(append(generated.Data, '\n'))
		return 0, err
	}
	return check(c, generated, project, snapshot)
}

// Use Go's own parser, without consulting a parent workspace or downloading tools.
func modulePath() (string, error) {
	if _, err := os.Stat("go.mod"); err != nil {
		return "", fmt.Errorf("run in a module root: %w", err)
	}
	cmd := exec.Command("go", "mod", "edit", "-json", "go.mod")
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=readonly", "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return "", fmt.Errorf("read go.mod: %s", strings.TrimSpace(string(exit.Stderr)))
		}
		return "", err
	}
	var mod struct{ Module struct{ Path string } }
	if err := json.Unmarshal(out, &mod); err != nil || mod.Module.Path == "" {
		return "", errors.New("check the module directive in go.mod")
	}
	return mod.Module.Path, nil
}

func initialize(module string) error {
	data, err := json.MarshalIndent(defaultConfig(module), "", "  ")
	if err != nil {
		return err
	}
	f, err := os.OpenFile(policy.Filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	_, err = f.Write(append(data, '\n'))
	return errors.Join(err, f.Close())
}

// Give every Go subprocess its own module files. Even -mod=readonly can
// populate missing checksums, which should never change the user's go.sum.
func moduleEnv(tmp string) ([]string, error) {
	for _, name := range []string{"go.mod", "go.sum"} {
		data, err := os.ReadFile(name)
		if name == "go.sum" && errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(tmp, name), data, 0600); err != nil {
			return nil, err
		}
	}
	// Keep the project's build selection, including flags saved with go env -w.
	// The last -mod and -modfile values take precedence.
	cmd := exec.Command("go", "env", "GOFLAGS")
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go env GOFLAGS: %w", err)
	}
	flags := fmt.Sprintf(`%s -mod=readonly "-modfile=%s"`, strings.TrimSpace(string(out)), filepath.Join(tmp, "go.mod"))
	return append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOFLAGS="+flags), nil
}

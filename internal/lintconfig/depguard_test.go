package lintconfig

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func TestSingleLayerNeedsNoDepguard(t *testing.T) {
	c := policy.Config{Module: "example.org/app", Layers: map[string]policy.Layer{
		"app": {Dirs: []string{"."}},
	}}
	if Depguard(c) != nil {
		t.Fatal("a single layer should allow all imports")
	}
}

func TestDepguardDirectoryBoundaries(t *testing.T) {
	c := policy.Config{Module: "example.org/app", Layers: map[string]policy.Layer{
		"root":   {Dirs: []string{"."}},
		"domain": {Dirs: []string{"domain"}, Allow: []string{"other"}},
		"infra":  {Dirs: []string{"infra"}},
		"other":  {Dirs: []string{"domain2", "infra2"}, Allow: []string{"infra"}},
	}}
	checkDepguard(t, c, map[string]string{
		"go.mod":          "module example.org/app\n\ngo 1.27.0\n",
		"root.go":         "package root\nimport _ \"example.org/app/infra\"\n",
		"domain/a.go":     "package domain\nimport _ `example.org/app/infra/sub`\n",
		"domain/sub/a.go": "package sub\nimport _ \"example.org/app/infra\"\n",
		"domain2/a.go":    "package domain2\nimport _ \"example.org/app/infra\"\n",
		"infra/a.go":      "package infra\n",
		"infra/sub/a.go":  "package sub\n",
		"infra2/a.go":     "package infra2\n",
		"domain/ok.go":    "package domain\nimport _ \"example.org/app/infra2\"\n",
	}, "root.go:2:", "domain/a.go:2:", "domain/sub/a.go:2:")
}

func TestDepguardExactPackages(t *testing.T) {
	c := policy.Config{Module: "example.org/app", Layers: map[string]policy.Layer{
		"client":  {ExactDirs: []string{"."}, Allow: []string{"http"}},
		"http":    {Dirs: []string{"api/http"}, Allow: []string{"library"}},
		"api":     {ExactDirs: []string{"api"}, Allow: []string{"library"}, DenyExactPackages: []string{"example.org/app/lib"}},
		"library": {Dirs: []string{"lib"}},
	}}
	checkDepguard(t, c, map[string]string{
		"go.mod":           "module example.org/app\n\ngo 1.27.4\n",
		"client.go":        "package client\nimport _ \"example.org/app/api\"\nimport _ \"example.org/app/api/http\"\n",
		"api/a.go":         "package api\nimport _ \"example.org/app/lib\"\nimport _ \"example.org/app/lib/v3\"\n",
		"api/b.go":         "package api\nimport _ `example.org/app/lib`\nimport _ `example.org/app/lib/v3`\n",
		"api/http/http.go": "package http\nimport _ \"example.org/app/lib\"\n",
		"lib/lib.go":       "package lib\n",
		"lib/v3/lib.go":    "package lib\n",
	}, "client.go:2:", "api/a.go:2:", "api/b.go:2:")
}

func checkDepguard(t *testing.T, c policy.Config, files map[string]string, locations ...string) {
	t.Helper()
	root := t.TempDir()
	for file, content := range files {
		p := filepath.Join(root, file)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	generated, err := Generate(c, false)
	if err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(t.TempDir(), "lint.json")
	if err := os.WriteFile(config, generated.Data, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("golangci-lint", "run", "-c", config, "--allow-parallel-runners", "--show-stats=false", "./...")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("expected violations: %v\n%s", err, out)
	}
	for _, want := range locations {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %s\n%s", want, out)
		}
	}
	if strings.Count(string(out), "(depguard)") != len(locations) {
		t.Fatalf("expected %d violations\n%s", len(locations), out)
	}
}

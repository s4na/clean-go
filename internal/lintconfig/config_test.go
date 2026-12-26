package lintconfig

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func TestGeneratedConfig(t *testing.T) {
	data, err := Generate(policy.Default("example.org/shop"))
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "lint.json")
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("golangci-lint", "config", "verify", "-c", file).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

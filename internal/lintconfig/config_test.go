package lintconfig

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func TestGeneratedConfig(t *testing.T) {
	generated, err := Generate(policy.Default("example.org/shop"), false)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "lint.json")
	if err := os.WriteFile(file, generated.Data, 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("golangci-lint", "config", "verify", "-c", file).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

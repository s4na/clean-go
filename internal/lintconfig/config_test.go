package lintconfig

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func TestGeneratedConfig(t *testing.T) {
	generated, err := Generate(policy.Default("example.org/shop"), true)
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

// Without an architecture rule or standard linters, running the generated
// config would make golangci-lint fail with "no linters enabled".
func TestStandardLinters(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		standard, architecture bool
		wantDefault            string
		wantRun                bool
	}{
		{"standard only", true, false, "standard", true},
		{"disabled", false, false, "none", false},
		{"architecture only", false, true, "none", true},
		{"architecture and standard", true, true, "standard", true},
	} {
		c := policy.Default("example.org/shop")
		if !tc.architecture {
			c.Layers = map[string]policy.Layer{"app": {Dirs: []string{"."}}}
		}
		out, err := Generate(c, tc.standard)
		if err != nil {
			t.Fatal(err)
		}
		var config struct {
			Linters struct {
				Default string
				Enable  []string
			}
		}
		if err := json.Unmarshal(out.Data, &config); err != nil {
			t.Fatal(err)
		}
		if config.Linters.Default != tc.wantDefault || out.Enabled != tc.wantRun {
			t.Errorf("%s: default=%s, enabled=%t, want %s, %t", tc.name, config.Linters.Default, out.Enabled, tc.wantDefault, tc.wantRun)
		}
		if slices.Contains(config.Linters.Enable, "depguard") != tc.architecture {
			t.Errorf("%s: unexpected depguard selection: %v", tc.name, config.Linters.Enable)
		}
	}
}

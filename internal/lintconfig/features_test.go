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

func TestFeatureRules(t *testing.T) {
	c := policy.Config{Module: "example.org/shop", Layers: map[string]policy.Layer{
		"inner": {Dirs: []string{"domain"}},
		"outer": {Dirs: []string{".", "billing", "orders", "orders2", "shared"}, Allow: []string{"inner"}},
	}, Features: map[string]policy.Feature{
		"orders":  {Dirs: []string{"orders", "domain/orders"}, Public: []string{"orders", "orders/api"}},
		"billing": {Dirs: []string{"billing"}},
	}}
	t.Chdir(t.TempDir())
	if err := os.WriteFile("go.mod", []byte("module example.org/shop\n\ngo 1.27.4\n"), 0644); err != nil {
		t.Fatal(err)
	}
	write := func(dir, imports string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "app.go"), []byte("package app\n"+imports), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("orders", "")
	write("orders/api", "import _ \"example.org/shop/domain/orders\"\n")
	write("orders/api/sub", "")
	write("orders/api2", "")
	write("domain/orders", "")
	write("orders2", "")
	write("billing", "import _ \"example.org/shop/orders\"\nimport _ `example.org/shop/orders/api`\nimport _ \"example.org/shop/orders2\"\n")
	generated, err := Generate(c, false)
	if err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(t.TempDir(), "lint.json")
	if err := os.WriteFile(config, generated.Data, 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("golangci-lint", "config", "verify", "-c", config).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	run := func() (string, error) {
		out, err := exec.Command("golangci-lint", "run", "-c", config, "--allow-parallel-runners", "--show-stats=false", "./...").CombinedOutput()
		return string(out), err
	}
	if out, err := run(); err != nil {
		t.Fatalf("permitted access: %v\n%s", err, out)
	}
	write("billing/client", "import _ \"example.org/shop/orders/api/sub\"\n")
	write("orders2", "import _ `example.org/shop/orders/api2`\n")
	write("shared", "import _ \"example.org/shop/domain/orders\"\n")
	write(".", "import _ \"example.org/shop/billing\"\n")
	write("domain", "import _ \"example.org/shop/orders/api\"\n")
	out, err := run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || strings.Count(out, "(depguard)") != 5 {
		t.Fatalf("expected five violations: %v\n%s", err, out)
	}
	for _, location := range []string{"billing/client/app.go:2:", "orders2/app.go:2:", "shared/app.go:2:", "app.go:2:", "domain/app.go:2:"} {
		if !strings.Contains("\n"+out, "\n"+location) {
			t.Errorf("missing %s\n%s", location, out)
		}
	}
}

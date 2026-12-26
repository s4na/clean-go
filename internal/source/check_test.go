package source

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func files(t *testing.T, inputs map[string]string) {
	t.Helper()
	t.Chdir(t.TempDir())
	for name, data := range inputs {
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSourcePermissions(t *testing.T) {
	files(t, map[string]string{
		"internal/orders/windows_windows.go": "//go:build windows\n\npackage orders\nimport _ \"shop/internal/ports\"",
		"internal/orders/orders_test.go":     "package orders\nimport _ \"shop/internal/store\"\nconst q = \"SELECT 1\"",
		"internal/orders/_template.go":       "package orders\nimport _ \"shop/internal/store\"\nconst q = \"SELECT 1\"",
		"internal/orders/.scratch.go":        "invalid",
		"internal/orderstore/file.go":        "package orderstore",
		"internal/app/run.go":                "package app\nimport _ \"shop/internal/store\"",
		"internal/store/db.go":               "package store\nconst q = \"SELECT 1\"",
		"internal/ports/p.go":                "package ports\nimport _ \"shop/internal2/store\"",
		"backup.go":                          "package shop\nconst q = \"VACUUM\"",
		"removed.go":                         "package shop\n// SELECT 1",
		"other/go.mod":                       "module other",
		"other/syntax.go":                    "invalid",
		"vendor/bad.go":                      "invalid",
		".git/bad.go":                        "invalid",
		"dist/bad.go":                        "invalid",
		"node_modules/bad.go":                "invalid",
	})
	c := policy.Config{Module: "shop", Layers: map[string]policy.Layer{"db": {Dirs: []string{"internal/store"}}},
		Source: &policy.Source{
			PackageRoot: "internal", OpenPackages: []string{"app"},
			Packages:  map[string][]string{"orders": {"ports", "store"}, "ports": {}, "store": {}},
			SQLLayers: []string{"db"}, SQLExceptions: []string{"backup.go", "removed.go", "deleted.go"},
		}}
	got, err := Check(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	var messages []string
	for _, f := range got {
		messages = append(messages, f.String())
	}
	want := []string{
		"internal/orderstore/file.go:1:1: source.packages: unclassified package: orderstore",
		"source.packages.unused: remove unused dependency: orders → store",
		"source.sqlExceptions.unused: remove unused SQL exception: removed.go",
		"source.sqlExceptions.unused: remove unused SQL exception: deleted.go",
	}
	if !slices.Equal(messages, want) {
		t.Fatalf("source permission findings: got %v, want %v", messages, want)
	}
}

func TestSourcePhysicalLocations(t *testing.T) {
	files(t, map[string]string{
		"child/source.go": "//go:build special\n\npackage child\n//line changed.go:99\nimport _ \"shop\\x2fapi\"\nconst q = \"SELECT private_column FROM payroll\"",
	})
	c := policy.Config{Module: "shop", Layers: map[string]policy.Layer{"db": {Dirs: []string{"store"}}},
		Source: &policy.Source{PackageRoot: ".", Packages: map[string][]string{"child": {}, "api": {}}, SQLLayers: []string{"db"}}}
	got, err := Check(c, nil)
	if err != nil || len(got) != 2 || got[0].At.Line != 5 || got[0].At.Filename != "child/source.go" ||
		!strings.Contains(got[0].Detail, `child → "api"`) || got[1].At.Line != 6 || strings.Contains(got[1].String(), "payroll") {
		t.Fatalf("source locations or redaction: %v, %v", got, err)
	}
	c.Source.SQLLayers = nil
	got, err = Check(c, nil)
	if err != nil || len(got) != 1 || got[0].Rule != "source.packages" {
		t.Fatalf("imports only: %v, %v", got, err)
	}
	c.Source = nil
	if got, err := Check(c, nil); err != nil || len(got) != 0 {
		t.Fatalf("disabled rules: %v, %v", got, err)
	}
}

func TestSourceParseFailure(t *testing.T) {
	files(t, map[string]string{"bad.go": "not a Go file"})
	c := policy.Config{Source: &policy.Source{PackageRoot: ".", Packages: map[string][]string{".": {}}}}
	if _, err := Check(c, nil); err == nil || !strings.Contains(err.Error(), "bad.go") {
		t.Fatalf("parse failure: %v", err)
	}
}

func TestSourceParseFailureHidesLiterals(t *testing.T) {
	files(t, map[string]string{"inner/hidden.go": `//go:build ignore

package inner
//line pretend.go:99
const q = "SELECT 1" "SELECT private_column FROM payroll"
`})
	c := policy.Config{Source: &policy.Source{SQLLayers: []string{"db"}},
		Layers: map[string]policy.Layer{"db": {Dirs: []string{"store"}}}}
	_, err := Check(c, nil)
	if err == nil || err.Error() != "inner/hidden.go:5:22: cannot parse Go source" {
		t.Fatalf("expected a physical location without source text, got %v", err)
	}
}

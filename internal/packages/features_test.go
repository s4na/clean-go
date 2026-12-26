package packages

import (
	"slices"
	"strings"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func TestFeatureImports(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod":                        "module example.org/shop\n\ngo 1.27.4\n",
		"orders/api/api.go":             "package api\nimport _ \"example.org/shop/core/orders\"\n",
		"core/orders/orders.go":         "package orders\n",
		"orders/api/private/private.go": "package private\n",
		"billing/billing.go":            "package billing\nimport _ \"example.org/shop/orders/api\"\n",
		"billing/tagged.go":             "//go:build forbidden\n\npackage billing\nimport _ \"example.org/shop/core/ord\\x65rs\"\n",
		"cmd/main.go":                   "//go:build forbidden\n\npackage main\nimport _ \"example.org/shop/orders/api/private\"\nfunc main() {}\n",
		"shared.go":                     "//go:build forbidden\n\npackage shared\nimport _ \"example.org/shop/core/orders\"\n",
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{
		"app": {Dirs: []string{".", "orders", "core", "billing", "cmd"}},
	}, Features: map[string]policy.Feature{
		"orders":  {Dirs: []string{"orders", "core/orders"}, Public: []string{"orders/api"}},
		"billing": {Dirs: []string{"billing"}},
	}}
	check := func() []Violation {
		t.Helper()
		g, err := Load(c, env)
		if err != nil {
			t.Fatal(err)
		}
		return g.Violations(c)
	}
	if got := check(); len(got) > 0 {
		t.Fatalf("public API may import its own implementation: %v", got)
	}
	c.BuildTags = []string{"forbidden"}
	got := check()
	want := [][]string{
		{module, module + "/core/orders"},
		{module + "/billing", module + "/core/orders"},
		{module + "/cmd", module + "/orders/api/private"},
	}
	if len(got) != len(want) {
		t.Fatalf("unexpected paths: %v", got)
	}
	for i, v := range got {
		if !slices.Equal(v.Path, want[i]) || v.Rule != "features.orders.public" || !strings.Contains(v.String(), "public package") {
			t.Errorf("unexpected violation %d: %v", i, v)
		}
	}
	c.Features = nil
	if got := check(); len(got) > 0 {
		t.Fatalf("features not configured: %v", got)
	}
}

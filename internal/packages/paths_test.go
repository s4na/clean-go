package packages

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func TestShortestPaths(t *testing.T) {
	c := policy.Config{Layers: map[string]policy.Layer{
		"domain": {DenyLayers: []string{"infra"}, DenyPackages: []string{"database/sql", "net/http"}},
		"infra":  {},
	}}
	g := Graph{
		Layers: map[string]string{"app/z": "domain", "app/a": "domain", "app/db": "infra"},
		Imports: map[string][]string{
			"app/a":               {"long", "x", "y"},
			"app/z":               {"x"},
			"long":                {"extra", "net/http2"},
			"extra":               {"database/sql"},
			"x":                   {"app/db", "database/sql/driver"},
			"y":                   {"database/sql"},
			"database/sql":        nil,
			"database/sql/driver": nil,
			"app/db":              nil,
			"net/http2":           nil,
		},
	}
	want := []string{
		"layers.domain.denyLayers[infra]: app/a → x → app/db",
		"layers.domain.denyLayers[infra]: app/z → x → app/db",
		"layers.domain.denyPackages[database/sql]: app/a → x → database/sql/driver",
		"layers.domain.denyPackages[database/sql]: app/z → x → database/sql/driver",
	}
	var first string
	for range 20 {
		got := g.Violations(c)
		if len(got) != len(want) {
			t.Fatalf("unexpected paths: %v", got)
		}
		for i, v := range got {
			if !strings.Contains(v.String(), want[i]) || !strings.Contains(v.String(), "interface") {
				t.Fatalf("diagnostic %d: %s", i, v)
			}
		}
		out := fmt.Sprint(got)
		if first != "" && out != first {
			t.Fatalf("diagnostics changed: %q -> %q", first, out)
		}
		first = out
	}
}

func TestDependencyInversion(t *testing.T) {
	c := policy.Default("example.com/shop")
	g := Graph{
		Layers:  map[string]string{"main": "cmd", "app": "usecase", "db": "outbound"},
		Imports: map[string][]string{"main": {"app", "db"}, "db": {"app", "database/sql"}, "app": nil, "database/sql": nil},
	}
	if got := g.Violations(c); len(got) > 0 {
		t.Fatalf("the interface owner does not import the implementation: %v", got)
	}
}

func TestExactPackagePaths(t *testing.T) {
	const legacy = "example.org/legacy"
	c := policy.Config{Layers: map[string]policy.Layer{
		"app": {DenyExactPackages: []string{legacy, legacy}},
	}}
	g := Graph{
		Layers: map[string]string{"direct": "app", "indirect": "app", "modern": "app"},
		Imports: map[string][]string{
			"direct":       {legacy},
			"indirect":     {"bridge", legacy + "/v3"},
			"modern":       {legacy + "/v3", legacy + "2"},
			"bridge":       {legacy},
			legacy:         nil,
			legacy + "/v3": nil,
			legacy + "2":   nil,
		},
	}
	got := g.Violations(c)
	want := [][]string{{"direct", legacy}, {"indirect", "bridge", legacy}}
	if len(got) != len(want) {
		t.Fatalf("unexpected exact package paths: %v", got)
	}
	for i, v := range got {
		if v.Rule != "layers.app.denyExactPackages[example.org/legacy]" || !slices.Equal(v.Path, want[i]) {
			t.Errorf("unexpected exact package path %d: %v", i, v)
		}
	}
}

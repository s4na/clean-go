package packages

import (
	"strings"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func TestDenyStructTags(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod": "module example.org/shop\n\ngo 1.27.4\n",
		"domain/item.go": "package domain\n//line template.txt:50\n" +
			"type Item struct {\n" +
			"  ID int `json:\"private_id\" validate:\"\"`\n" +
			"  Label string `jsonx:\"name\" note:\"json\"`\n" +
			"  Data struct { hidden int \"db:\\\"-\\\"\" }\n" +
			"}\n" +
			"func build() { var _ struct { ID int `json:\"local_id\"` } }\n",
		"domain/off.go": "//go:build excluded\n\npackage domain\ntype Extra struct { ID int `json:\"id\"` }\n",
		"api/item.go":   "package api\ntype Item struct { ID int `json:\"id\"` }\n",
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{
		"domain": {Dirs: []string{"domain"}, DenyStructTags: []string{"json", "validate", "db"}},
		"api":    {Dirs: []string{"api"}},
	}}
	g, err := Load(c, env)
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		line int
		key  string
	}{{4, "json"}, {4, "validate"}, {6, "db"}, {8, "json"}}
	if len(g.Findings) != len(want) {
		t.Fatalf("expected four forbidden tags, got %v", g.Findings)
	}
	for i, f := range g.Findings {
		if f.At.Filename != "domain/item.go" || f.At.Line != want[i].line ||
			f.Rule != "layers.domain.denyStructTags["+want[i].key+"]" || strings.Contains(f.Detail, "_id") {
			t.Errorf("unexpected tag finding %d: %v", i, f)
		}
	}

	c.Layers["domain"] = policy.Layer{Dirs: []string{"domain"}}
	g, err = Load(c, env)
	if err != nil || len(g.Findings) != 0 {
		t.Fatalf("tag restrictions disabled: %v, %v", g, err)
	}
}

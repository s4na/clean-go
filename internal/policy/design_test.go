package policy

import (
	"strings"
	"testing"
)

func TestDesignCounterexample(t *testing.T) {
	c := Config{Layers: map[string]Layer{
		"domain": {Allow: []string{"shared"}, DenyLayers: []string{"infra"}},
		"shared": {Allow: []string{"infra"}},
		"infra":  {},
	}}
	if err := c.ValidateDesign(); err == nil || !strings.Contains(err.Error(), "domain → shared → infra") {
		t.Fatalf("expected the full forbidden path, got %v", err)
	}
	for _, name := range []string{"domain", "shared"} {
		layer := c.Layers[name]
		c.Layers[name] = Layer{DenyLayers: layer.DenyLayers}
		if err := c.ValidateDesign(); err != nil {
			t.Errorf("without %s's permission: %v", name, err)
		}
		c.Layers[name] = layer
	}
}

func TestDesignCycle(t *testing.T) {
	c := Config{Layers: map[string]Layer{
		"a": {Allow: []string{"a", "c", "b"}},
		"b": {Allow: []string{"a"}},
		"c": {Allow: []string{"a"}},
	}}
	if err := c.ValidateDesign(); err == nil || !strings.Contains(err.Error(), "a → b → a") {
		t.Fatalf("expected the first cycle in lexical order, got %v", err)
	}
	c.Layers["a"] = Layer{Allow: []string{"a"}}
	if err := c.ValidateDesign(); err != nil {
		t.Errorf("same-layer permissions must not form a cycle: %v", err)
	}
	c.Layers["a"] = Layer{DenyLayers: []string{"a"}}
	if err := c.ValidateDesign(); err == nil {
		t.Error("accepted a ban on same-layer imports")
	}
}

func TestAllThreeLayerDesigns(t *testing.T) {
	// The six bits represent all possible edges between distinct layers.
	const (
		ds = 1 << iota
		di
		sd
		si
		id
		is
	)
	edges := []struct {
		bit      int
		from, to string
	}{
		{ds, "domain", "shared"}, {di, "domain", "infra"},
		{sd, "shared", "domain"}, {si, "shared", "infra"},
		{id, "infra", "domain"}, {is, "infra", "shared"},
	}
	for mask := range 64 {
		c := Config{Layers: map[string]Layer{
			"domain": {DenyLayers: []string{"infra"}},
			"shared": {},
			"infra":  {},
		}}
		for _, edge := range edges {
			if mask&edge.bit != 0 {
				layer := c.Layers[edge.from]
				layer.Allow = append(layer.Allow, edge.to)
				c.Layers[edge.from] = layer
			}
		}

		// Enumerate both simple domain-to-infra paths and all five simple
		// cycles directly, without using the graph traversal under test.
		has := func(bits int) bool { return mask&bits == bits }
		forbidden := has(di) || has(ds|si)
		cycle := has(ds|sd) || has(di|id) || has(si|is) || has(ds|si|id) || has(di|is|sd)
		if err := c.ValidateDesign(); (err != nil) != (forbidden || cycle) {
			t.Errorf("edges %06b: forbidden=%t cycle=%t, got %v", mask, forbidden, cycle, err)
		}
		// A forbidden path must not mask an undetected cycle.
		c.Layers["domain"] = Layer{Allow: c.Layers["domain"].Allow}
		if err := c.ValidateDesign(); (err != nil) != cycle {
			t.Errorf("edges %06b without bans: cycle=%t, got %v", mask, cycle, err)
		}
	}
}

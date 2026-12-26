//go:build clean_go_core

package main

import (
	"os"
	"strings"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func TestCoreConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("go.mod", []byte("module shop\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := run([]string{"init"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(policy.Filename)
	if err != nil {
		t.Fatal(err)
	}
	c, err := policy.Parse(data, "shop")
	if err != nil || c.GoogleStyle || c.GeneralLint || len(c.Layers) == 0 {
		t.Fatalf("invalid core defaults: %s, %v", data, err)
	}
	if _, err := run([]string{"config", "--style"}); err == nil || !strings.Contains(err.Error(), "--style") {
		t.Fatalf("expected an unsupported style error, got %v", err)
	}
	for _, tc := range []struct{ options, want string }{
		{"", "googleStyle"},
		{`"googleStyle":false,"generalLint":true,`, "generalLint"},
		{`"googleStyle":true,"generalLint":false,`, "googleStyle"},
		{`"googleStyle":false,"generalLint":false,"source":{"requireReasons":["nolint"]},`, "source.requireReasons"},
	} {
		config := `{"module":"shop",` + tc.options + `"layers":{"shop":{"dirs":["."]}}}`
		if err := os.WriteFile(policy.Filename, []byte(config), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := run([]string{"check"}); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("expected core to reject %s for %s, got %v", tc.want, config, err)
		}
	}
}

package policy

import (
	"strings"
	"testing"
)

func TestRejectInvalidSettings(t *testing.T) {
	for _, tt := range []struct{ layers, want string }{
		{`"one":{"dirs":["."],"allow":["other"]}`, "other"},
		{`"one":{"dirs":["."],"denyLayers":["other"]}`, "other"},
		{`"one":{"dirs":["."],"Allow":["one"]}`, "Allow"},
		{`"one":{"dirs":["."],"dirs":["x"]}`, "dirs"},
		{`"one":{"dirs":["."],"forbid":["unknown"]}`, "unknown"},
		{`"one":{"dirs":["."],"denyStructTags":[""]}`, "layers.one.denyStructTags"},
		{`"one":{"dirs":["."],"denyStructTags":["db","db"]}`, "layers.one.denyStructTags"},
		{`"one":{"dirs":["."],"denyStructTags":["json:"]}`, "layers.one.denyStructTags"},
		{`"one":{"dirs":["."],"denyStructTags":["js on"]}`, "layers.one.denyStructTags"},
		{`"one":{"dirs":["."],"denyStructTags":["db\n"]}`, "layers.one.denyStructTags"},
		{`"one":{"dirs":["."],"narrowInterfaces":null}`, "narrowInterfaces"},
		{`"one":{"dirs":["."],"narrowInterfaces":"true"}`, "narrowInterfaces"},
		{`"one":{"dirs":["."],"denyTypes":["bad path"]}`, "denyTypes"},
		{`"one":{"dirs":["."],"constructIn":[]}`, "constructIn"},
		{`"one":{"dirs":["."],"constructIn":["unknown"]}`, "unknown"},
		{`"one":{"dirs":["."],"interfaceProviders":["shop/shared"]}`, "localInterfaces"},
		{`"one":{"dirs":["."],"localInterfaces":true,"interfaceProviders":["shopx/shared"]}`, "interfaceProviders"},
		{`"one":{"dirs":["."],"forbid":["os.GetEnv"]}`, "os.GetEnv"},
		{`"one":{"dirs":["."],"forbid":["rand.Int"]}`, "rand.Int"},
		{`"one":{"dirs":["."],"forbidGlobals":"true"}`, "forbidGlobals"},
		{`"one":{"dirs":["../another"]}`, "../another"},
		{`"one":{"exactDirs":[]}`, "exactDirs"},
		{`"one":{"exactDirs":["../api"]}`, "layers.one.exactDirs"},
		{`"one":{"exactDirs":["api/..."]}`, "invalid module-relative directory"},
		{`"one":{"dirs":["api"],"denyExactPackages":["example.org/legacy#"]}`, "invalid import path"},
		{`"one":{"exactDirs":["api/*"]}`, "layers.one.exactDirs"},
		{`"one":{"dirs":["api"],"denyExactPackages":["."]}`, "layers.one.denyExactPackages"},
		{`"one":{"dirs":["api"],"denyExactPackages":["example.org/legacy$"]}`, "layers.one.denyExactPackages"},
		{`"one":{"dirs":["."],"allow":["two"]},"two":{"dirs":["b"],"allow":["one"]}`, "one → two → one"},
	} {
		_, err := Parse([]byte(`{"module":"shop","layers":{`+tt.layers+`}}`), "shop")
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: want error containing %q, got %v", tt.layers, tt.want, err)
		}
	}
}

func TestCheckDefaults(t *testing.T) {
	defaults := Default("shop")
	if !defaults.GoogleStyle || !defaults.GeneralLint {
		t.Fatal("init must enable both optional checks")
	}

	for _, tc := range []struct {
		options        string
		style, general bool
	}{
		{"", true, true},
		{`"googleStyle":false,`, false, true},
		{`"generalLint":false,`, true, false},
		{`"googleStyle":false,"generalLint":false,`, false, false},
		{`"googleStyle":true,"generalLint":true,`, true, true},
	} {
		c, err := Parse([]byte(`{`+tc.options+`"module":"shop","layers":{"app":{"dirs":["."]}}}`), "shop")
		if err != nil {
			t.Fatal(err)
		}
		if c.GoogleStyle != tc.style || c.GeneralLint != tc.general {
			t.Errorf("options %q: googleStyle=%t, generalLint=%t, want %t, %t", tc.options, c.GoogleStyle, c.GeneralLint, tc.style, tc.general)
		}
		if len(c.Layers) != 1 {
			t.Errorf("unexpected defaults in custom layers: %v", c.Layers)
		}
	}
}

func TestOptionalChecksRequireBooleans(t *testing.T) {
	for _, key := range []string{"generalLint", "googleStyle"} {
		for _, value := range []string{"null", `"false"`, "1"} {
			data := `{"module":"shop","layers":{"app":{"dirs":["."]}},"` + key + `":` + value + `}`
			if _, err := Parse([]byte(data), "shop"); err == nil || !strings.Contains(err.Error(), key) {
				t.Errorf("%s=%s: expected error naming the option, got %v", key, value, err)
			}
		}
	}
}

func TestLayerDirectories(t *testing.T) {
	c, err := Parse([]byte(`{
		"module":"shop",
		"layers":{
			"contract":{"exactDirs":["api","."],"dirs":["models"]},
			"storage":{"exactDirs":["api/store"],"denyExactPackages":["example.org/legacy"]}
		}
	}`), "shop")
	if err != nil {
		t.Fatal(err)
	}
	layer := c.Layers["contract"]
	for _, dir := range []string{".", "api", "models", "models/items"} {
		if !layer.Owns(dir) {
			t.Errorf("missing directory %q", dir)
		}
	}
	for _, dir := range []string{"api/store", "models2", "other"} {
		if layer.Owns(dir) {
			t.Errorf("unexpected directory %q", dir)
		}
	}
}

func TestInterfaceProviders(t *testing.T) {
	const layers = `{"module":"shop","layers":{"app":{"dirs":["app"],"localInterfaces":true,"interfaceProviders":[`
	parse := func(entries string) (Config, error) {
		return Parse([]byte(layers+entries+`]}}}`), "shop")
	}
	for _, entry := range []string{
		"shop#", "#Reader", "shop#_", "shop#type", "shop#Reader#", "shop#ports.Reader",
		"shop#Reader[T]", "shop#*", "shop/../other#Reader", "shopx/ports#Reader",
	} {
		if _, err := parse(`"` + entry + `"`); err == nil || !strings.Contains(err.Error(), "layers.app.interfaceProviders") {
			t.Errorf("invalid provider %q: %v", entry, err)
		}
	}
	c, err := parse(`"shop#Reader","shop/ports#Writer","shop/ports#Δ","shop/shared"`)
	if err != nil {
		t.Fatal(err)
	}
	layer := c.Layers["app"]
	for _, tc := range []struct {
		pkg, name string
		want      bool
	}{
		{"shop", "Reader", true},
		{"shop/ports", "Writer", true},
		{"shop/ports", "Δ", true},
		{"shop/ports", "Reader", false},
		{"shop/ports", "WriterTo", false},
		{"shop/ports/sub", "Writer", false},
		{"shop/shared", "Reader", true},
		{"shop/shared/sub", "Reader", false},
	} {
		if got := layer.AllowsInterface(tc.pkg, tc.name); got != tc.want {
			t.Errorf("permission for %s.%s = %t, want %t", tc.pkg, tc.name, got, tc.want)
		}
	}
}

func TestBoundaryOptions(t *testing.T) {
	if d := Default("shop"); d.NeedsTypes() || d.NeedsTags() {
		t.Fatal("default checks unexpectedly request package sources")
	}
	for _, narrow := range []bool{false, true} {
		option := ""
		if narrow {
			option = `,"narrowInterfaces":true`
		}
		c, err := Parse([]byte(`{"module":"shop","layers":{"app":{"dirs":["."],"denyStructTags":["json","x-db"]`+option+`}}}`), "shop")
		if err != nil {
			t.Fatal(err)
		}
		if c.NeedsTypes() != narrow || !c.NeedsTags() || len(c.Layers["app"].DenyStructTags) != 2 {
			t.Fatalf("unexpected tag or type checks with narrowInterfaces=%t", narrow)
		}
	}
}

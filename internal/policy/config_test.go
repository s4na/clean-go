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
		{`"one":{"dirs":["."],"denyTypes":["bad path"]}`, "denyTypes"},
		{`"one":{"dirs":["."],"constructIn":[]}`, "constructIn"},
		{`"one":{"dirs":["."],"constructIn":["unknown"]}`, "unknown"},
		{`"one":{"dirs":["."],"interfaceProviders":["shop/shared"]}`, "localInterfaces"},
		{`"one":{"dirs":["."],"localInterfaces":true,"interfaceProviders":["shopx/shared"]}`, "interfaceProviders"},
		{`"one":{"dirs":["."],"forbid":["os.GetEnv"]}`, "os.GetEnv"},
		{`"one":{"dirs":["."],"forbid":["rand.Int"]}`, "rand.Int"},
		{`"one":{"dirs":["."],"forbidGlobals":"true"}`, "forbidGlobals"},
		{`"one":{"dirs":["../another"]}`, "../another"},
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

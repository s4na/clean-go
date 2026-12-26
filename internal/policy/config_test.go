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

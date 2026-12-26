package policy

import (
	"strings"
	"testing"
)

func TestParseFeatures(t *testing.T) {
	for _, tt := range []struct{ features, want string }{
		{"", "at least one feature"},
		{`"orders":{"dirs":["orders"]},"orders2":{"dirs":["orders2"]}`, ""},
		{`"root":{"dirs":["."],"public":["."]},"orders":{"dirs":["orders"]}`, ""},
		{`"":{"dirs":["orders"]}`, "valid name"},
		{`"orders":{"dirs":[]}`, "dirs"},
		{`"orders":{"dirs":["orders/**"]}`, "orders/**"},
		{`"orders":{"dirs":["../orders"]}`, "../orders"},
		{`"orders":{"dirs":["orders./impl"]}`, "orders./impl"},
		{`"orders":{"dirs":["orders","orders"]}`, "overlaps"},
		{`"one":{"dirs":["orders"]},"two":{"dirs":["orders/api"]}`, "overlaps"},
		{`"one":{"dirs":["orders/api"]},"two":{"dirs":["orders"]}`, "overlaps"},
		{`"orders":{"dirs":["orders"],"public":["orders2"]}`, "public"},
		{`"orders":{"dirs":["orders"],"public":["orders/../billing"]}`, "public"},
		{`"orders":{"dirs":["orders"],"public":["orders/api","orders/api"]}`, "public"},
		{`"orders":{"dirs":["orders"],"publish":["orders/api"]}`, "publish"},
	} {
		raw := `{"module":"shop","layers":{"app":{"dirs":[".","orders","orders2"]}},"features":{` + tt.features + `}}`
		_, err := Parse([]byte(raw), "shop")
		if (tt.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), tt.want) {
			t.Errorf("features %s: expected %q, got %v", tt.features, tt.want, err)
		}
	}
}

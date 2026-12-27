package policy

import (
	"strings"
	"testing"
)

func TestBuildVariants(t *testing.T) {
	parse := func(value string) (Config, error) {
		return Parse([]byte(`{"module":"shop","layers":{"app":{"dirs":["."]}},"buildVariants":`+value+`}`), "shop")
	}
	const win = `{"goos":"windows","goarch":"amd64","buildTags":["pro","debug"]}`
	c, err := parse("[" + win + "]")
	if err != nil || len(c.BuildVariants) != 1 || c.BuildVariants[0].String() != "windows/amd64 cgo=false tags=[debug,pro]" {
		t.Fatalf("unexpected variants: %v, %v", c.BuildVariants, err)
	}
	for _, value := range []string{
		`null`, `[null]`, `[{"goos":"windows"}]`, `[{"goarch":"amd64"}]`,
		`[{"goos":"linux","goarch":"amd64","cgo":null}]`,
		`[{"goos":"linux","goarch":"amd64","buildTags":null}]`,
		`[{"goos":"linux","goarch":"amd64","tags":[]}]`,
		`[{"goos":"linux","goarch":"amd64","buildTags":["a,b"]}]`,
		`[{"goos":"linux","goarch":"amd64","buildTags":["a","a"]}]`,
		`[` + win + `,{"goos":"windows","goarch":"amd64","cgo":false,"buildTags":["debug","pro"]}]`,
	} {
		if _, err := parse(value); err == nil || !strings.Contains(err.Error(), "buildVariants") {
			t.Errorf("expected buildVariants error for %s, got %v", value, err)
		}
	}
}

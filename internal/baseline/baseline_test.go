package baseline

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

const module = "example.com/shop"

var (
	pathIssue = Issue{Rule: "layers.domain.denyLayers[infra]", Detail: "domain → shared → infra"}
	lintIssue = Issue{
		Rule: "forbidigo", File: "internal/domain/time.go", Detail: "time.Now is forbidden",
		Source: "func order() {\n\treturn time.Now()\n}",
	}
)

func encode(t *testing.T, issues ...Issue) []byte {
	t.Helper()
	data, err := Encode(module, issues)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestStableEncoding(t *testing.T) {
	// Pin the v1 format so that a refactor cannot silently invalidate existing files.
	const want = `{
  "version": 1,
  "module": "example.com/shop",
  "entries": {
    "6392dc1ad2389ad43d4ef1b38f31fd1d098d74d478fb72896a324d972422d7fd": 1,
    "d80a905f26ce08e6d897d0ec8526cb153c1cadf44a6327d8ec508f2120b7ada7": 2
  }
}
`
	for _, issues := range [][]Issue{{pathIssue, lintIssue, lintIssue}, {lintIssue, pathIssue, lintIssue}} {
		if got := encode(t, issues...); string(got) != want {
			t.Errorf("unexpected baseline:\n%s", got)
		}
	}
}

func TestCompareOccurrences(t *testing.T) {
	indented := lintIssue
	indented.Source = "  func order() {\r\n   return time.Now()  \r\n }"
	blank := lintIssue
	blank.Source = "   "
	data := encode(t, lintIssue, pathIssue, lintIssue)
	for _, tt := range []struct {
		current  []Issue
		fresh    []int
		resolved int
	}{
		{nil, nil, 3},
		{[]Issue{pathIssue, indented, indented}, nil, 0},
		{[]Issue{lintIssue}, nil, 2},
		{[]Issue{indented, blank, pathIssue, lintIssue, indented, blank}, []int{1, 4, 5}, 0},
		{[]Issue{pathIssue, pathIssue, blank}, []int{1, 2}, 2},
	} {
		fresh, resolved, err := Compare(module, data, tt.current)
		if err != nil || !slices.Equal(fresh, tt.fresh) || resolved != tt.resolved {
			t.Errorf("want fresh=%v resolved=%d, got fresh=%v resolved=%d err=%v", tt.fresh, tt.resolved, fresh, resolved, err)
		}
	}
	fresh, resolved, err := Compare(module, encode(t), []Issue{blank, blank})
	if err != nil || !slices.Equal(fresh, []int{0, 1}) || resolved != 0 {
		t.Fatalf("empty baseline: %v, %d, %v", fresh, resolved, err)
	}
}

func TestReplacementIsNew(t *testing.T) {
	for _, pair := range [][2]Issue{
		{pathIssue, {Rule: pathIssue.Rule, Detail: "domain → api → infra"}},
		{pathIssue, {Rule: "layers.other.allow", Detail: pathIssue.Detail}},
		{lintIssue, {Rule: lintIssue.Rule, File: "new.go", Detail: lintIssue.Detail, Source: lintIssue.Source}},
		{lintIssue, {Rule: lintIssue.Rule, File: lintIssue.File, Detail: "new message", Source: lintIssue.Source}},
		{lintIssue, {Rule: lintIssue.Rule, File: lintIssue.File, Detail: lintIssue.Detail, Source: "func bill() {\nreturn time.Now()\n}"}},
		{{"rule", "a.go", "diagnostic", `f("x  y")`}, {"rule", "a.go", "diagnostic", `f("x y")`}},
		{{"rule", "a.go", "a\nb", "c"}, {"rule", "a.go", "a", "b\nc"}},
	} {
		fresh, resolved, err := Compare(module, encode(t, pair[0]), []Issue{pair[1]})
		if err != nil || !slices.Equal(fresh, []int{0}) || resolved != 1 {
			t.Errorf("replacement %v: fresh=%v resolved=%d err=%v", pair, fresh, resolved, err)
		}
	}
}

func TestInvalidBaseline(t *testing.T) {
	key := strings.Repeat("a", 64)
	object := func(entries string) string {
		return `{"version":1,"module":"example.com/shop","entries":{` + entries + `}}`
	}
	for _, data := range []string{
		"", "null", "{", object("") + "{}",
		`{"version":1,"module":"example.com/shop"}`,
		`{"version":1,"module":"example.com/shop","entries":null}`,
		`{"version":1,"module":"example.com/shop","entries":[]}`,
		`{"module":"example.com/shop","entries":{}}`,
		`{"version":1,"entries":{}}`,
		`{"version":2,"module":"example.com/shop","entries":{}}`,
		`{"version":1,"module":"other","entries":{}}`,
		`{"version":1,"module":"example.com/shop","entries":{},"ignore":true}`,
		`{"version":1,"module":"example.com/shop","Entries":{}}`,
		`{"version":1,"version":1,"module":"example.com/shop","entries":{}}`,
		object(fmt.Sprintf(`%q:1,%q:2`, key, key)),
		object(fmt.Sprintf(`%q:1`, key[1:])),
		object(fmt.Sprintf(`%q:1`, strings.ToUpper(key))),
		object(fmt.Sprintf(`%q:1`, strings.Repeat("z", 64))),
		object(fmt.Sprintf(`%q:%d,%q:1`, key, math.MaxInt, strings.Repeat("b", 64))),
	} {
		if _, _, err := Compare(module, []byte(data), nil); err == nil {
			t.Errorf("accepted invalid baseline %q", data)
		}
	}
	for _, n := range []string{"0", "-1", "0.5", "1e3", "1.0", "null", "true", `"1"`, "18446744073709551616"} {
		data := object(fmt.Sprintf(`%q:%s`, key, n))
		if _, _, err := Compare(module, []byte(data), nil); err == nil {
			t.Errorf("accepted invalid count %s", n)
		}
	}
}

func TestInvalidIssue(t *testing.T) {
	for _, mod := range []string{"", ".", "example.com/../shop", "bad module"} {
		if _, err := Encode(mod, nil); err == nil {
			t.Errorf("accepted invalid module %q", mod)
		}
	}
	data := encode(t, pathIssue)
	for _, issue := range []Issue{
		{Detail: "path"}, {Rule: "rule"},
		{"rule", "C:/absolute.go", "message", "line"},
		{"rule", "/absolute.go", "message", "line"},
		{"rule", "../escape.go", "message", "line"},
		{"rule", "example.go", "message", "secret\xff"},
	} {
		issues := []Issue{lintIssue, issue}
		if out, err := Encode(module, issues); err == nil || bytes.Contains(out, []byte("secret")) || strings.Contains(err.Error(), "secret") {
			t.Errorf("unexpected result: %q, %v", out, err)
		}
		if fresh, resolved, err := Compare(module, data, issues); err == nil || len(fresh) != 0 || resolved != 0 {
			t.Errorf("unexpected partial result: %v, %d, %v", fresh, resolved, err)
		}
	}
}

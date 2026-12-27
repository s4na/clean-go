package main

import (
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s4na/clean-go/internal/baseline"
)

func TestRejectIncompleteReports(t *testing.T) {
	for _, tc := range []struct {
		data  string
		found bool
	}{
		{"", false}, {"{}", false}, {`{"Issues":null}`, false},
		{`{"Issues":[]}`, true}, {`{"Issues":[{}]}`, false},
		{`{"Issues":[{"FromLinter":"typecheck","Text":"broken package"}]}`, true},
		{`{"Issues":[{"FromLinter":"x","Pos":{"Filename":"../outside.go","Line":2}}]}`, true},
	} {
		if err := new(report).lintJSON([]byte(tc.data), tc.found, ""); err == nil {
			t.Errorf("accepted %q, found %t", tc.data, tc.found)
		}
	}
	if err := new(report).lintJSON([]byte(`{"Issues":[]}`), false, ""); err != nil {
		t.Fatal(err)
	}
}

func TestLintBaselineTracksFunction(t *testing.T) {
	t.Chdir(t.TempDir())
	const source = `package sample
func A() {
	println(42)
}
func B() {
	println(42)
}
`
	check := func(text string, line int) *report {
		t.Helper()
		if err := os.WriteFile("code.go", []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		file, err := filepath.Abs("code.go")
		if err != nil {
			t.Fatal(err)
		}
		data := fmt.Sprintf(`{"Issues":[{"FromLinter":"forbidigo","Text":"avoid println","Pos":{"Filename":%q,"Line":%d,"Column":2}}]}`, file, line)
		r := new(report)
		if err := r.lintJSON([]byte(data), true, ""); err != nil {
			t.Fatal(err)
		}
		if len(r.messages) != 1 || !strings.HasPrefix(r.messages[0], "code.go:") {
			t.Fatalf("diagnostics %v", r.messages)
		}
		return r
	}
	data, err := baseline.Encode("example.com/shop", check(source, 3).issues)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ line, want int }{{4, 0}, {7, 1}} {
		fresh, resolved, err := baseline.Compare("example.com/shop", data, check("\n"+source, tc.line).issues)
		if err != nil || len(fresh) != tc.want || resolved != tc.want {
			t.Errorf("line %d: fresh %v, resolved %d, error %v", tc.line, fresh, resolved, err)
		}
	}
}

func TestLintModuleDirective(t *testing.T) {
	t.Chdir(t.TempDir())
	const directive = "exclude example.com/deprecated v0.1.2"
	if err := os.WriteFile("go.mod", []byte("module shop\n\n"+directive+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	data := []byte(`{"Issues":[{"FromLinter":"gomoddirectives","Text":"exclude directive is not allowed","Pos":{"Filename":"go.mod","Line":3,"Column":1}}]}`)
	r := new(report)
	if err := r.lintJSON(data, true, ""); err != nil {
		t.Fatal(err)
	}
	if len(r.issues) != 1 || r.issues[0].Source != directive {
		t.Fatalf("expected go.mod directive, got %v", r.issues)
	}
}

func TestBaselineRedactsMalformedSource(t *testing.T) {
	t.Chdir(t.TempDir())
	const src = `//go:build ignore

package sample
import _ "example.com/shop/store"
//line pretend.go:99
const q = "SELECT 1" "SELECT private_column FROM payroll"
`
	if err := os.WriteFile("hidden.go", []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	// An imports-only check can report a finding before the baseline
	// needs to parse the full body to identify its enclosing declaration.
	pos := token.Position{Filename: "hidden.go", Line: 4, Column: 8}
	err := new(report).at(pos, "source.packages", "unexpected dependency")
	if err == nil || err.Error() != "read baseline source hidden.go:4:8: hidden.go:6:22: cannot parse Go source" {
		t.Fatalf("expected physical positions without source text, got %v", err)
	}
}

func TestRejectIncompleteVariantDiagnostics(t *testing.T) {
	for _, issue := range []string{
		`{}`,
		`{"FromLinter":"forbidigo","Text":"no location"}`,
		`{"FromLinter":"other","Text":"unexpected rule","Pos":{"Filename":"file.go","Line":1}}`,
	} {
		data := []byte(`{"Issues":[` + issue + `]}`)
		if err := (*report)(nil).lintJSON(data, true, "linux/amd64"); err == nil {
			t.Errorf("accepted invalid build variant issue %s", issue)
		}
	}
}

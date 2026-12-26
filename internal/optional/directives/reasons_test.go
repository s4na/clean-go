package directives

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

func parseLiterals(t *testing.T, src string) (*token.FileSet, *ast.File) {
	t.Helper()
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "input.go", "package input\n"+src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return set, file
}

func TestInspectReasons(t *testing.T) {
	set, file := parseLiterals(t, `//declscope:shared
//declscope:shared(test) // ...
//declscope:ignore boundary,qualify
//declscope:ignore boundary // 123
//declscope:ignore boundary // 既存の呼び出し元が参照するため
//declscope:shared(test) // reused by integration tests
//declscope:sharedExtra
// declscope:shared
/* //declscope:shared */
const text = "//declscope:shared"
//nolint:errcheck
//nolint:errcheck // Best effort cleanup.
//nolint:other
`)
	type finding struct {
		line int
		name string
	}
	directives := []string{"declscope:shared", "declscope:shared(test)", "declscope:ignore", "nolint:errcheck"}
	var got []finding
	Inspect(file, directives, func(pos token.Pos, name string) {
		got = append(got, finding{set.Position(pos).Line, name})
	})
	want := []finding{
		{2, "declscope:shared"},
		{3, "declscope:shared(test)"},
		{4, "declscope:ignore"},
		{5, "declscope:ignore"},
		{12, "nolint:errcheck"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("directive findings = %v, want %v", got, want)
	}
}

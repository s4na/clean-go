package source

import (
	"go/ast"
	"go/parser"
	"go/token"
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

func TestInspectSQL(t *testing.T) {
	for _, tc := range []struct {
		src   string
		count int
	}{
		{`const q = "SEL" + ("ECT id FROM items")`, 1},
		{`const q = "SELECT 1" + " UNION SELECT 2"`, 1},
		{`const q = "\x53ELECT 1"`, 1},
		{"const q = `-- note\n/* block */ sElEcT\nid from items`", 1},
		{`const q = "WITH t AS (SELECT 1) SELECT * FROM t"`, 1},
		{`const q = "INSERT OR REPLACE INTO t VALUES (?)"`, 1},
		{`const q = "UPDATE items SET id=1"`, 1},
		{`const q = "DELETE FROM items"`, 1},
		{`const q = "CREATE UNIQUE INDEX idx ON t(id)"`, 1},
		{`const q = "PRAGMA data_version"`, 1},
		{`var q = prefix + f("SELECT 1") + ("DEL" + "ETE FROM t")`, 2},
		{`var q = 1 + 2`, 0},
		{`const q = "Select an item"`, 0},
		{`const q = "Log: " + "SELECT * FROM items"`, 0},
		{`// SELECT * FROM items`, 0},
		{"type T struct { X string `select id from t` }", 0},
	} {
		set, file := parseLiterals(t, tc.src)
		count := 0
		inspectSQL(file, func(pos token.Pos) {
			count++
			if at := set.Position(pos); at.Line != 2 || at.Column < 9 {
				t.Errorf("unexpected SQL location %s", at)
			}
		})
		if count != tc.count {
			t.Errorf("SQL findings for %q = %d, want %d", tc.src, count, tc.count)
		}
	}
}

package diagnostic

import (
	"errors"
	"go/token"
	"os"
	"testing"
)

func TestParseFileReusesFileSet(t *testing.T) {
	set := token.NewFileSet()
	if _, err := ParseFile(set, "one.go", "package one", 0); err != nil {
		t.Fatal(err)
	}
	_, err := ParseFile(set, "two.go", "package two\n//line pretend.go:22\nconst a = )", 0)
	if err == nil || err.Error() != "two.go:3:11: cannot parse Go source" {
		t.Fatalf("wrong file or position: %v", err)
	}
	t.Chdir(t.TempDir())
	if _, err := ParseFile(set, "missing.go", nil, 0); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lost filesystem error: %v", err)
	}
}

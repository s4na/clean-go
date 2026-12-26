package projectlint

import (
	"os"
	"strings"
	"testing"
)

func TestGeneralLint(t *testing.T) {
	t.Chdir(t.TempDir())
	check := func(name string, enabled bool, want string, wantStandard bool) {
		t.Helper()
		file, standard, err := Select(enabled)
		if err != nil || file != want || standard != wantStandard {
			t.Errorf("%s: standard=%t, file=%q, error=%v, want %t, %q, nil", name, standard, file, err, wantStandard, want)
		}
	}
	check("disabled", false, "", false)
	check("fallback", true, "", true)
	write := func(name string) {
		t.Helper()
		if err := os.WriteFile(name, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{".golangci.yml", ".golangci.yaml", ".golangci.toml", ".golangci.json"} {
		write(file)
		check("project", true, file, false)
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
	}
	write(".golangci.yml")
	write(".golangci.json")
	check("ignore project", false, "", false)
	if _, _, err := Select(true); err == nil || !strings.Contains(err.Error(), ".golangci.yml and .golangci.json") {
		t.Fatalf("expected conflicting lint files to be named, got %v", err)
	}
}

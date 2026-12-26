package main

import "testing"

func TestVersionOutsideModule(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", "")
	for _, arg := range []string{"version", "--version"} {
		if code, err := run([]string{arg}); err != nil || code != 0 {
			t.Errorf("%s outside a module returned %d, %v", arg, code, err)
		}
	}
}

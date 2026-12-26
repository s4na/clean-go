// Package projectlint selects a project's existing golangci-lint settings
// or the built-in standard linters when no settings file exists.
package projectlint

import (
	"errors"
	"fmt"
	"os"
)

// Select looks only in the current module root. Disabled checks never
// consult project files, including when multiple configurations exist.
func Select(enabled bool) (file string, standard bool, err error) {
	if !enabled {
		return "", false, nil
	}
	for _, ext := range []string{"yml", "yaml", "toml", "json"} {
		name := ".golangci." + ext
		if _, err := os.Lstat(name); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return "", false, err
		}
		if file != "" {
			return "", false, fmt.Errorf("multiple lint configurations: choose one of %s and %s", file, name)
		}
		file = name
	}
	return file, file == "", nil
}

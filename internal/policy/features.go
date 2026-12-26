package policy

import (
	"fmt"
	"maps"
	"slices"
)

// A feature can span several layers. Public lists exact package directories,
// so adding a subpackage below a public API does not implicitly expose it.
type Feature struct {
	Dirs   []string `json:"dirs"`
	Public []string `json:"public,omitempty"`
}

// Owns reports whether the module-relative package directory belongs to f.
func (f Feature) Owns(dir string) bool {
	return inDirs(f.Dirs, dir)
}

func (c Config) validateFeatures() error {
	if c.Features != nil && len(c.Features) == 0 {
		return fmt.Errorf("define at least one feature in features or omit it")
	}
	type owner struct{ name, dir string }
	var roots []owner
	for _, name := range slices.Sorted(maps.Keys(c.Features)) {
		f := c.Features[name]
		if !namePattern.MatchString(name) || len(f.Dirs) == 0 {
			return fmt.Errorf("features.%s needs a valid name and at least one directory in dirs", name)
		}
		for _, dir := range f.Dirs {
			if !validDirectory(dir) {
				return fmt.Errorf("features.%s.dirs: invalid module-relative directory %q", name, dir)
			}
			for _, prev := range roots {
				if containsDir(prev.dir, dir) || containsDir(dir, prev.dir) {
					return fmt.Errorf("features.%s.dirs: %q overlaps features.%s.dirs %q", name, dir, prev.name, prev.dir)
				}
			}
			roots = append(roots, owner{name, dir})
		}
		for i, dir := range f.Public {
			if !validDirectory(dir) || !f.Owns(dir) || slices.Contains(f.Public[:i], dir) {
				return fmt.Errorf("features.%s.public: specify a unique package inside dirs, got %q", name, dir)
			}
		}
	}
	return nil
}

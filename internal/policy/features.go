package policy

import (
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// A feature can span several layers. Public lists exact package directories,
// so adding a subpackage below a public API does not implicitly expose it.
type Feature struct {
	Dirs   []string `json:"dirs"`
	Public []string `json:"public,omitempty"`
}

func containsDir(root, dir string) bool {
	return dir == root || (root != "." && strings.HasPrefix(dir, root+"/"))
}

// Owns reports whether the module-relative package directory belongs to f.
func (f Feature) Owns(dir string) bool {
	for _, root := range f.Dirs {
		if containsDir(root, dir) {
			return true
		}
	}
	return false
}

var featurePath = regexp.MustCompile(`^[a-zA-Z0-9_+./~-]+$`)

func validFeaturePath(dir string) bool {
	if dir == "." {
		return true
	}
	// No element of an import path may end with a dot.
	return fs.ValidPath(dir) && featurePath.MatchString(dir) && !strings.Contains(dir+"/", "./")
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
			if !validFeaturePath(dir) {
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
			if !validFeaturePath(dir) || !f.Owns(dir) || slices.Contains(f.Public[:i], dir) {
				return fmt.Errorf("features.%s.public: specify a unique package inside dirs, got %q", name, dir)
			}
		}
	}
	return nil
}

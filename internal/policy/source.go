package policy

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
)

// Source adds checks on files independently of the current build selection.
// Package names are relative to PackageRoot. SQL exceptions are relative to go.mod.
type Source struct {
	PackageRoot    string              `json:"packageRoot,omitempty"`
	Packages       map[string][]string `json:"packages,omitempty"`
	OpenPackages   []string            `json:"openPackages,omitempty"`
	SQLLayers      []string            `json:"sqlLayers,omitempty"`
	SQLExceptions  []string            `json:"sqlExceptions,omitempty"`
	RequireReasons []string            `json:"requireReasons,omitempty"`
}

var directivePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]*(?::[A-Za-z0-9_.,-]+)?(?:\([A-Za-z0-9_.-]+\))?$`)

func (s Source) validate(layers map[string]Layer) error {
	if s.PackageRoot != "" || s.Packages != nil || s.OpenPackages != nil {
		if err := s.validatePackages(); err != nil {
			return err
		}
	}
	if s.SQLLayers != nil || s.SQLExceptions != nil {
		if err := s.validateSQL(layers); err != nil {
			return err
		}
	}
	if s.RequireReasons != nil && len(s.RequireReasons) == 0 {
		return fmt.Errorf("source.requireReasons: list at least one directive or omit this setting")
	}
	for i, directive := range s.RequireReasons {
		if !directivePattern.MatchString(directive) || slices.Contains(s.RequireReasons[:i], directive) {
			return fmt.Errorf("source.requireReasons: expected a unique directive without //, got %q", directive)
		}
	}
	if len(s.Packages)+len(s.SQLLayers)+len(s.RequireReasons) == 0 {
		return fmt.Errorf("source: configure packages, sqlLayers or requireReasons, or omit source")
	}
	return nil
}

func (s Source) validatePackages() error {
	if !validDirectory(s.PackageRoot) || len(s.Packages) == 0 {
		return fmt.Errorf("source: specify a valid module-relative packageRoot and at least one entry in packages")
	}
	for i, pkg := range s.OpenPackages {
		_, restricted := s.Packages[pkg]
		if !validDirectory(pkg) || restricted || slices.Contains(s.OpenPackages[:i], pkg) {
			return fmt.Errorf("source.openPackages: expected a unique directory outside the packages list, got %q", pkg)
		}
	}
	for _, pkg := range slices.Sorted(maps.Keys(s.Packages)) {
		if !validDirectory(pkg) {
			return fmt.Errorf("source.packages: invalid directory %q relative to packageRoot", pkg)
		}
		targets := s.Packages[pkg]
		for i, target := range targets {
			_, registered := s.Packages[target]
			if !registered && !slices.Contains(s.OpenPackages, target) {
				return fmt.Errorf("source.packages.%s: register %q in packages or openPackages", pkg, target)
			}
			if target == pkg || slices.Contains(targets[:i], target) {
				return fmt.Errorf("source.packages.%s: expected a unique dependency on another package, got %q", pkg, target)
			}
		}
	}
	return nil
}

func (s Source) validateSQL(layers map[string]Layer) error {
	if len(s.SQLLayers) == 0 {
		return fmt.Errorf("source.sqlLayers: specify at least one layer where SQL is allowed")
	}
	for i, name := range s.SQLLayers {
		if _, ok := layers[name]; !ok || slices.Contains(s.SQLLayers[:i], name) {
			return fmt.Errorf("source.sqlLayers: expected a unique layer name, got %q", name)
		}
	}
	for i, file := range s.SQLExceptions {
		base := path.Base(file)
		if !validImportPath(file) || strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_") ||
			!strings.HasSuffix(base, ".go") || strings.HasSuffix(base, "_test.go") || slices.Contains(s.SQLExceptions[:i], file) {
			return fmt.Errorf("source.sqlExceptions: expected a unique module-relative production Go file, got %q", file)
		}
		for _, layer := range s.SQLLayers {
			if layers[layer].Owns(path.Dir(file)) {
				return fmt.Errorf("source.sqlExceptions: remove %q, SQL is already allowed in layer %s", file, layer)
			}
		}
	}
	return nil
}

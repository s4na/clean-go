// Package policy describes the module's layers and their dependency rules.
package policy

import (
	"encoding/json/v2"
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
)

const Filename = ".clean-go.json"

type Config struct {
	GoogleStyle bool               `json:"googleStyle,omitempty"`
	Module      string             `json:"module"`
	Layers      map[string]Layer   `json:"layers"`
	BuildTags   []string           `json:"buildTags,omitempty"`
	Features    map[string]Feature `json:"features,omitempty"`
}

type Layer struct {
	Dirs          []string `json:"dirs"`
	Allow         []string `json:"allow"`
	DenyLayers    []string `json:"denyLayers,omitempty"`
	DenyPackages  []string `json:"denyPackages,omitempty"`
	Forbid        []string `json:"forbid,omitempty"`
	ForbidGlobals bool     `json:"forbidGlobals,omitempty"`
}

func Default(module string) Config {
	return Config{
		Module: module,
		Layers: map[string]Layer{
			"domain":  {Dirs: []string{"internal/domain"}, Allow: []string{}, DenyLayers: []string{"infra"}, DenyPackages: []string{"database/sql", "net/http"}},
			"usecase": {Dirs: []string{"internal/usecase"}, Allow: []string{"domain"}, DenyLayers: []string{"infra"}, DenyPackages: []string{"database/sql", "net/http"}},
			"handler": {Dirs: []string{"internal/handler"}, Allow: []string{"usecase"}},
			"infra":   {Dirs: []string{"internal/infra"}, Allow: []string{"usecase", "domain"}},
			"cmd":     {Dirs: []string{"cmd"}, Allow: []string{"handler", "infra", "usecase", "domain"}},
		},
	}
}

var namePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
var tagPattern = regexp.MustCompile(`^[a-zA-Z0-9_.]+$`)

func Parse(data []byte, module string) (Config, error) {
	var c Config
	if err := json.Unmarshal(data, &c, json.RejectUnknownMembers(true)); err != nil {
		return Config{}, err
	}
	if c.Module != module {
		return Config{}, fmt.Errorf("module %q does not match go.mod (%q)", c.Module, module)
	}
	if len(c.Layers) == 0 {
		return Config{}, fmt.Errorf("define at least one layer in layers")
	}
	for _, tag := range c.BuildTags {
		if !tagPattern.MatchString(tag) {
			return Config{}, fmt.Errorf("invalid buildTags entry %q", tag)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(c.Layers)) {
		layer := c.Layers[name]
		if !namePattern.MatchString(name) || len(layer.Dirs) == 0 {
			return Config{}, fmt.Errorf("layers.%s needs a valid name and at least one directory in dirs", name)
		}
		for _, dir := range layer.Dirs {
			if !fs.ValidPath(dir) || strings.ContainsAny(dir, `\*?[]{}:$ `) {
				return Config{}, fmt.Errorf("layers.%s.dirs: invalid module-relative directory %q", name, dir)
			}
		}
		for _, pkg := range layer.DenyPackages {
			if !fs.ValidPath(pkg) || pkg == "." || strings.ContainsAny(pkg, `\*?[]{}:$ `) {
				return Config{}, fmt.Errorf("layers.%s.denyPackages: invalid import path %q", name, pkg)
			}
		}
		for _, id := range layer.Forbid {
			if !knownFunction(id) {
				return Config{}, fmt.Errorf("layers.%s.forbid: unsupported identifier %q (see docs/purity.md)", name, id)
			}
		}
		for _, to := range slices.Concat(layer.Allow, layer.DenyLayers) {
			if _, ok := c.Layers[to]; !ok {
				return Config{}, fmt.Errorf("layers.%s references unknown layer %q", name, to)
			}
		}
	}
	if err := c.validateFeatures(); err != nil {
		return Config{}, err
	}
	return c, c.ValidateDesign()
}

// AllowsImport defines the direct layer rule for both depguard and the
// resolved imports reported by Go.
func (c Config) AllowsImport(from, to string) bool {
	return from == to || slices.Contains(c.Layers[from].Allow, to)
}

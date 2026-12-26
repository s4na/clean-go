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
	GoogleStyle bool               `json:"googleStyle"`
	GeneralLint bool               `json:"generalLint"`
	Module      string             `json:"module"`
	Layers      map[string]Layer   `json:"layers"`
	BuildTags   []string           `json:"buildTags,omitempty"`
	Features    map[string]Feature `json:"features,omitempty"`
}

type Layer struct {
	Dirs               []string `json:"dirs"`
	Allow              []string `json:"allow"`
	DenyLayers         []string `json:"denyLayers,omitempty"`
	DenyPackages       []string `json:"denyPackages,omitempty"`
	Forbid             []string `json:"forbid,omitempty"`
	ForbidGlobals      bool     `json:"forbidGlobals,omitempty"`
	InterfaceProviders []string `json:"interfaceProviders,omitempty"`
	DenyTypes          []string `json:"denyTypes,omitempty"`
	LocalInterfaces    bool     `json:"localInterfaces,omitempty"`
	ConstructIn        []string `json:"constructIn,omitempty"`
}

// Apply the same defaults to init and to files that omit these settings.
// Leave layers empty here so parsing never merges in extra directories.
func defaultChecks() Config {
	return Config{GoogleStyle: true, GeneralLint: true}
}

// Default groups packages by dependency direction. Also recognize the
// original handler and infra roots so existing trees need no file moves.
func Default(module string) Config {
	c := defaultChecks()
	c.Module = module
	c.Layers = map[string]Layer{
		"domain":   {Dirs: []string{"internal/domain"}, Allow: []string{}, DenyLayers: []string{"outbound"}, DenyPackages: []string{"database/sql", "net/http"}},
		"usecase":  {Dirs: []string{"internal/usecase"}, Allow: []string{"domain"}, DenyLayers: []string{"outbound"}, DenyPackages: []string{"database/sql", "net/http"}},
		"inbound":  {Dirs: []string{"internal/adapter/inbound", "internal/handler"}, Allow: []string{"usecase"}},
		"outbound": {Dirs: []string{"internal/adapter/outbound", "internal/infra"}, Allow: []string{"usecase", "domain"}},
		"cmd":      {Dirs: []string{"cmd"}, Allow: []string{"inbound", "outbound", "usecase", "domain"}},
	}
	return c
}

var importPattern = regexp.MustCompile(`^[a-zA-Z0-9_.~+/-]+$`)
var namePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
var tagPattern = regexp.MustCompile(`^[a-zA-Z0-9_.]+$`)

func Parse(data []byte, module string) (Config, error) {
	c := defaultChecks()
	// JSON null would otherwise silently turn a check off.
	booleans := json.UnmarshalFunc(func(raw []byte, dest *bool) error {
		if string(raw) == "null" {
			return fmt.Errorf("expected true or false")
		}
		return json.Unmarshal(raw, dest)
	})
	if err := json.Unmarshal(data, &c, json.RejectUnknownMembers(true), json.WithUnmarshalers(booleans)); err != nil {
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
		if len(layer.InterfaceProviders) != 0 && !layer.LocalInterfaces {
			return Config{}, fmt.Errorf("layers.%s.interfaceProviders requires localInterfaces", name)
		}
		for _, pkg := range layer.InterfaceProviders {
			if !importPattern.MatchString(pkg) || !fs.ValidPath(pkg) || (pkg != c.Module && !strings.HasPrefix(pkg, c.Module+"/")) {
				return Config{}, fmt.Errorf("layers.%s.interfaceProviders: expected a module package, got %q", name, pkg)
			}
		}
		for _, pkg := range layer.DenyTypes {
			if !importPattern.MatchString(pkg) || !fs.ValidPath(pkg) || pkg == "." {
				return Config{}, fmt.Errorf("layers.%s.denyTypes: invalid package %q", name, pkg)
			}
		}
		if layer.ConstructIn != nil && len(layer.ConstructIn) == 0 {
			return Config{}, fmt.Errorf("layers.%s.constructIn: specify at least one layer", name)
		}
		for _, to := range slices.Concat(layer.Allow, layer.DenyLayers, layer.ConstructIn) {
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

// NeedsTypes keeps the normal import-only path independent of the compiler.
func (c Config) NeedsTypes() bool {
	for _, layer := range c.Layers {
		if len(layer.DenyTypes) > 0 || layer.LocalInterfaces || len(layer.ConstructIn) > 0 {
			return true
		}
	}
	return false
}

// Package policy describes the module's layers and their dependency rules.
package policy

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"go/token"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const Filename = ".clean-go.json"

type Config struct {
	GoogleStyle   bool               `json:"googleStyle"`
	GeneralLint   bool               `json:"generalLint"`
	Module        string             `json:"module"`
	Layers        map[string]Layer   `json:"layers"`
	BuildTags     []string           `json:"buildTags,omitempty"`
	BuildVariants []BuildVariant     `json:"buildVariants,omitempty"`
	Features      map[string]Feature `json:"features,omitempty"`
	Source        *Source            `json:"source,omitempty"`
}

type Layer struct {
	Dirs               []string `json:"dirs,omitempty"`
	ExactDirs          []string `json:"exactDirs,omitempty"`
	Allow              []string `json:"allow"`
	DenyLayers         []string `json:"denyLayers,omitempty"`
	DenyPackages       []string `json:"denyPackages,omitempty"`
	DenyExactPackages  []string `json:"denyExactPackages,omitempty"`
	Forbid             []string `json:"forbid,omitempty"`
	ForbidGlobals      bool     `json:"forbidGlobals,omitempty"`
	InterfaceProviders []string `json:"interfaceProviders,omitempty"`
	DenyTypes          []string `json:"denyTypes,omitempty"`
	DenyStructTags     []string `json:"denyStructTags,omitempty"`
	NarrowInterfaces   bool     `json:"narrowInterfaces,omitempty"`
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
	// Explicit [] means a package can import no peers. Reject null in
	// source and variant rules without changing older settings that accept null.
	strictValues := json.UnmarshalFromFunc(func(d *jsontext.Decoder, _ any) error {
		if d.PeekKind() == 'n' && jsontext.Pointer("/buildVariants").Contains(d.StackPointer()) {
			return fmt.Errorf("omit an optional buildVariants setting instead of using null")
		}
		if d.PeekKind() == 'n' && jsontext.Pointer("/source").Contains(d.StackPointer()) {
			return fmt.Errorf("omit an optional source setting instead of using null")
		}
		return errors.ErrUnsupported
	})
	opts := json.WithUnmarshalers(json.JoinUnmarshalers(booleans, strictValues))
	if err := json.Unmarshal(data, &c, json.RejectUnknownMembers(true), opts); err != nil {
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
	if err := validateVariants(c.BuildVariants); err != nil {
		return Config{}, err
	}
	for _, name := range slices.Sorted(maps.Keys(c.Layers)) {
		layer := c.Layers[name]
		if !namePattern.MatchString(name) || len(layer.Dirs)+len(layer.ExactDirs) == 0 {
			return Config{}, fmt.Errorf("layers.%s needs a valid name and at least one directory in dirs or exactDirs", name)
		}
		if err := layer.validatePaths(name); err != nil {
			return Config{}, err
		}
		for _, id := range layer.Forbid {
			if !knownFunction(id) {
				return Config{}, fmt.Errorf("layers.%s.forbid: unsupported identifier %q (see docs/purity.md)", name, id)
			}
		}
		for i, key := range layer.DenyStructTags {
			// The same key syntax as reflect.StructTag.
			invalid := key == "" || strings.ContainsAny(key, ` :"`) || strings.IndexFunc(key, unicode.IsControl) >= 0
			if invalid || slices.Contains(layer.DenyStructTags[:i], key) {
				return Config{}, fmt.Errorf("layers.%s.denyStructTags: expected a unique struct tag key, got %q", name, key)
			}
		}
		if len(layer.InterfaceProviders) != 0 && !layer.LocalInterfaces {
			return Config{}, fmt.Errorf("layers.%s.interfaceProviders requires localInterfaces", name)
		}
		for _, provider := range layer.InterfaceProviders {
			pkg, typeName, named := strings.Cut(provider, "#")
			if !validImportPath(pkg) || (pkg != c.Module && !strings.HasPrefix(pkg, c.Module+"/")) {
				return Config{}, fmt.Errorf("layers.%s.interfaceProviders: expected a module package, got %q", name, provider)
			}
			if named && (typeName == "_" || !token.IsIdentifier(typeName)) {
				return Config{}, fmt.Errorf("layers.%s.interfaceProviders: expected an interface name after # in %q", name, provider)
			}
		}
		for _, pkg := range layer.DenyTypes {
			if !validImportPath(pkg) {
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
	if c.Source != nil {
		if err := c.Source.validate(c.Layers); err != nil {
			return Config{}, err
		}
	}
	return c, c.ValidateDesign()
}

func validDirectory(dir string) bool {
	return dir == "." || validImportPath(dir)
}

func validImportPath(pkg string) bool {
	// No element of an import path may end with a dot.
	return fs.ValidPath(pkg) && importPattern.MatchString(pkg) && !strings.Contains(pkg+"/", "./")
}

func (l Layer) validatePaths(name string) error {
	for _, field := range []struct {
		key       string
		paths     []string
		directory bool
	}{
		{"dirs", l.Dirs, true},
		{"exactDirs", l.ExactDirs, true},
		{"denyPackages", l.DenyPackages, false},
		{"denyExactPackages", l.DenyExactPackages, false},
	} {
		for _, path := range field.paths {
			if field.directory {
				if !validDirectory(path) {
					return fmt.Errorf("layers.%s.%s: invalid module-relative directory %q", name, field.key, path)
				}
			} else if !validImportPath(path) {
				return fmt.Errorf("layers.%s.%s: invalid import path %q", name, field.key, path)
			}
		}
	}
	return nil
}

// Owns reports whether the module-relative package directory belongs to l.
// An exact entry never changes how a recursive entry in any layer matches.
func (l Layer) Owns(dir string) bool {
	return slices.Contains(l.ExactDirs, dir) || inDirs(l.Dirs, dir)
}

func inDirs(dirs []string, dir string) bool {
	for _, root := range dirs {
		if containsDir(root, dir) {
			return true
		}
	}
	return false
}

func containsDir(root, dir string) bool {
	return dir == root || (root != "." && strings.HasPrefix(dir, root+"/"))
}

// AllowsInterface matches the defining package, optionally narrowed to one
// declared name. Neither form extends to subpackages.
func (l Layer) AllowsInterface(pkg, name string) bool {
	return slices.Contains(l.InterfaceProviders, pkg) || slices.Contains(l.InterfaceProviders, pkg+"#"+name)
}

// AllowsImport defines the direct layer rule for both depguard and the
// resolved imports reported by Go.
func (c Config) AllowsImport(from, to string) bool {
	return from == to || slices.Contains(c.Layers[from].Allow, to)
}

// ChecksTypes selects the layers whose own declarations need type information.
// Construction checks also need to inspect callers in other layers.
func (l Layer) ChecksTypes() bool {
	return len(l.DenyTypes) > 0 || l.LocalInterfaces || l.NarrowInterfaces
}

// NeedsTypes keeps import and struct tag checks independent of the compiler.
func (c Config) NeedsTypes() bool {
	for _, layer := range c.Layers {
		if layer.ChecksTypes() || len(layer.ConstructIn) > 0 {
			return true
		}
	}
	return false
}

// NeedsTags requests the original files for struct tag checks.
func (c Config) NeedsTags() bool {
	for _, layer := range c.Layers {
		if len(layer.DenyStructTags) != 0 {
			return true
		}
	}
	return false
}

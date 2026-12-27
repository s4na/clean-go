package packages

import (
	"slices"
	"strings"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func TestBuildSpecificAlias(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod": "module example.org/shop\n\ngo 1.27.4\n",
		"domain/api.go": `package domain
import "example.org/shop/shared"
func Save(shared.Text) {}
`,
		"shared/plain.go": "//go:build !windows || !amd64 || cgo || legacy\n\npackage shared\ntype Text = string\n",
		"shared/db_windows_amd64.go": `//go:build !cgo && !legacy

package shared
import "example.org/shop/db"
type Text = db.Text
`,
		"db/text.go": "package db\ntype Text struct{}\n",
	})
	env = append(env, "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=1", "GOFLAGS=-mod=readonly -tags=legacy")
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{
		"domain": {Dirs: []string{"domain"}, Allow: []string{"shared"}, DenyPackages: []string{module + "/db"}, DenyTypes: []string{module + "/db"}},
		"shared": {Dirs: []string{"shared"}, Allow: []string{"db"}},
		"db":     {Dirs: []string{"db"}},
	}}
	if got, err := CheckBuilds(c, env); err != nil || len(got.Findings)+len(got.Violations) != 0 {
		t.Fatalf("active build: %+v, %v", got, err)
	}
	c.BuildVariants = []policy.BuildVariant{
		{GOOS: "windows", GOARCH: "amd64", BuildTags: []string{"legacy"}},
		{GOOS: "windows", GOARCH: "amd64"},
		{GOOS: "windows", GOARCH: "386"},
	}
	got, err := CheckBuilds(c, env)
	if err != nil || len(got.Violations) != 1 || len(got.Findings) != 1 {
		t.Fatalf("expected one path and one type finding: %+v, %v", got, err)
	}
	const suffix = " (windows/amd64 cgo=false tags=[])"
	v, f := got.Violations[0], got.Findings[0]
	if v.Rule != "layers.domain.denyPackages["+module+"/db]"+suffix ||
		!slices.Equal(v.Path, []string{module + "/domain", module + "/shared", module + "/db"}) ||
		f.Rule != "layers.domain.denyTypes["+module+"/db]"+suffix || f.At.Filename != "domain/api.go" ||
		!strings.Contains(f.Detail, module+"/db.Text") {
		t.Fatalf("wrong build or diagnostic: %v, %v", v, f)
	}
}

func TestNoMixedBuildPath(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod":               "module example.org/shop\n\ngo 1.27.4\n",
		"domain/domain.go":     "package domain\n",
		"domain/use_linux.go":  "package domain\nimport _ \"example.org/shop/shared\"\n",
		"shared/shared.go":     "package shared\n",
		"shared/db_windows.go": "package shared\nimport _ \"example.org/shop/db\"\n",
		"shared/db.go":         "//go:build licensed && cgo\n\npackage shared\nimport _ \"example.org/shop/db\"\n",
		"db/db.go":             "package db\n",
	})
	env = append(env, "GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=0")
	c := policy.Config{Module: module, BuildTags: []string{"licensed"}, Layers: map[string]policy.Layer{
		"domain": {Dirs: []string{"domain"}, Allow: []string{"shared"}, DenyExactPackages: []string{module + "/db"}},
		"shared": {Dirs: []string{"shared"}, Allow: []string{"db"}},
		"db":     {Dirs: []string{"db"}},
	}}
	// Only domain is a prohibited source. No selected build contains both edges.
	c.BuildVariants = []policy.BuildVariant{{GOOS: "windows", GOARCH: "amd64"}, {GOOS: "linux", GOARCH: "amd64", Cgo: true}}
	if got, err := CheckBuilds(c, env); err != nil || len(got.Violations) != 0 {
		t.Fatalf("mixed mutually exclusive edges: %v, %v", got, err)
	}
	c.BuildVariants[1].BuildTags = []string{"licensed"}
	if got, err := CheckBuilds(c, env); err != nil || len(got.Violations) != 1 || !strings.Contains(got.Violations[0].Rule, "linux/amd64 cgo=true tags=[licensed]") {
		t.Fatalf("missed licensed cgo path: %v, %v", got, err)
	}
}

func TestBuildFailure(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod":    "module example.org/shop\n\ngo 1.27.4\n",
		"shop.go":   "package shop\n",
		"broken.go": "//go:build broken\n\npackage shop\nvar _ Missing\n",
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{"app": {Dirs: []string{"."}, LocalInterfaces: true}}}
	for _, v := range []policy.BuildVariant{
		{GOOS: "linux", GOARCH: "badarch"},
		{GOOS: "js", GOARCH: "wasm", Cgo: true},
		{GOOS: "linux", GOARCH: "amd64", BuildTags: []string{"broken"}},
	} {
		c.BuildVariants = []policy.BuildVariant{v}
		if _, err := CheckBuilds(c, env); err == nil || !strings.Contains(err.Error(), v.String()) {
			t.Errorf("expected failure identifying %s, got %v", v, err)
		}
	}
}

func TestInvalidActivePlatform(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod":  "module example.org/shop\n\ngo 1.27.4\n",
		"shop.go": "package shop\n",
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{"app": {Dirs: []string{"."}}}}
	for _, target := range [][]string{
		{"GOOS=linux", "GOARCH=badarch", "CGO_ENABLED=0"},
		{"GOOS=linux", "GOARCH=amd64 ", "CGO_ENABLED=0"},
		{"GOOS=js", "GOARCH=wasm", "CGO_ENABLED=1"},
	} {
		if _, err := CheckBuilds(c, append(env, target...)); err == nil || !strings.Contains(err.Error(), "unsupported active build") {
			t.Errorf("expected invalid active target %v to fail, got %v", target, err)
		}
	}
}

func TestSelectPurityBuilds(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod":          "module example.org/shop\n\ngo 1.27.4\n",
		"domain/item.go":  "package domain\n",
		"domain/clock.go": "//go:build clock\n\npackage domain\nimport t \"time\"\nfunc Save(){ _ = t.Now }\n",
		"other/time.go":   "package other\nimport _ \"time\"\n",
		"api/state.go":    "//go:build state\n\npackage api\nvar State int\n",
	})
	env = append(env, "GOFLAGS=-mod=readonly -tags=clock")
	c := policy.Config{Module: module, BuildTags: []string{"state"}, Layers: map[string]policy.Layer{
		"domain": {Dirs: []string{"domain"}, Forbid: []string{"time.Now"}},
		"other":  {Dirs: []string{"other"}},
		"api":    {Dirs: []string{"api"}, ForbidGlobals: true},
	}, BuildVariants: []policy.BuildVariant{
		{GOOS: "linux", GOARCH: "amd64"},
		{GOOS: "linux", GOARCH: "amd64", BuildTags: []string{"state"}},
		{GOOS: "linux", GOARCH: "amd64", BuildTags: []string{"clock"}},
	}}
	got, err := CheckBuilds(c, env)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(got.PurityBuilds, c.BuildVariants[1:], func(a, b policy.BuildVariant) bool { return a.String() == b.String() }) {
		t.Fatalf("expected only state and clock builds to run linters, got %v", got.PurityBuilds)
	}
}

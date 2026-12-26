package packages

import (
	"strings"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func TestNarrowInterfaces(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod": "module example.org/shop\n\ngo 1.27.4\n",
		"ports/store.go": `package ports
type Lookup interface{ Find() }
type Store interface{ Lookup; Delete(); Save() }
`,
		"app/use.go": `package app
import (
	"io"
	"example.org/shop/ports"
)
type Alias = ports.Store
type Local interface{ Open(); Close() }
type Handler struct{}
func (Handler) Read(s Alias) {
	if s == nil { return }
	(s).Find()
	s.Find()
	func(s Alias) { All(s) }(nil)
}
func Bind(a, b ports.Store) {
	_ = a.Save
	defer func() { a.Find() }()
	b.Delete()
}
func Start(l Local) { l.Open() }

func All(s Alias) { s.Find(); s.Save(); s.Delete() }
func Forward(s Alias) { s.Find(); All(s) }
func Store(s Alias) { var saved Alias = s; s.Find(); _ = saved }
func Assert(s Alias) { s.Find(); _ = s.(Local) }
func Reassign(s Alias) { s.Find(); s = nil }
func Unused(s Alias) {}
func Generic[T ports.Store](s T) { s.Find() }
func Standard(s io.ReadWriter) { s.Read(nil) }
`,
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{
		"ports": {Dirs: []string{"ports"}},
		"app":   {Dirs: []string{"app"}, Allow: []string{"ports"}, NarrowInterfaces: true},
	}}
	g, err := Load(c, env)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"s uses 1 of 3 methods of example.org/shop/ports.Store. Accept a smaller interface with Find.",
		"a uses 2 of 3 methods of example.org/shop/ports.Store. Accept a smaller interface with Find, Save.",
		"b uses 1 of 3 methods of example.org/shop/ports.Store. Accept a smaller interface with Delete.",
		"l uses 1 of 2 methods of example.org/shop/app.Local. Accept a smaller interface with Open.",
	}
	if len(g.Findings) != len(want) {
		t.Fatalf("expected only direct method selections, got %v", g.Findings)
	}
	for i, f := range g.Findings {
		if f.Rule != "layers.app.narrowInterfaces" || f.Detail != want[i] ||
			!strings.HasPrefix(f.String(), "app/use.go:") {
			t.Errorf("want %s, got %v", want[i], f)
		}
	}
	app := c.Layers["app"]
	app.NarrowInterfaces = false
	c.Layers["app"] = app
	if g, err := Load(c, env); err != nil || len(g.Findings) != 0 {
		t.Fatalf("disabled check: %v, %v", g, err)
	}
}

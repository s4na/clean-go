package packages

import (
	"os"
	"strings"
	"testing"

	"github.com/s4na/clean-go/internal/policy"
)

func TestContracts(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod": "module example.org/shop\n\ngo 1.27.4\n",
		"model/alias.go": `package model
import "database/sql"
type Text = sql.NullString
type Port interface{Save() error}
type Box[T any] struct{ Value T; Next *Box[T] }
type Record struct{ Text Text }
`,
		"app/api.go": `package app
import (
	m "example.org/shop/model"
	"io"
)
type Reader interface { Read() (map[string][]*m.Text,error) }
type PortAlias = m.Port
type Input struct{ P []PortAlias }
func Wrap(m.Box[m.Text]) {}
func Expose() m.Record {panic("unimplemented")}
func Accept(io.Reader) {}
func private() { _=m.Text{} }
func many(...m.Text) {}
`,
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{
		"app":   {Dirs: []string{"app"}, Allow: []string{"model"}, DenyTypes: []string{"database/sql"}, LocalInterfaces: true},
		"model": {Dirs: []string{"model"}},
	}}
	g, err := Load(c, env)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"6:database/sql.NullString", "8:example.org/shop/model.Port", "9:database/sql.NullString", "10:database/sql.NullString", "13:database/sql.NullString"}
	if len(g.Findings) != len(want) {
		t.Fatalf("got %v", g.Findings)
	}
	for i, f := range g.Findings {
		line, typ, _ := strings.Cut(want[i], ":")
		if !strings.HasPrefix(f.String(), "app/api.go:"+line+":") || !strings.Contains(f.Detail, typ) {
			t.Errorf("want %s got %v", want[i], f)
		}
	}
	app := c.Layers["app"]
	app.InterfaceProviders = []string{module + "/model"}
	app.DenyTypes = nil
	c.Layers["app"] = app
	g, err = Load(c, env)
	if err != nil || len(g.Findings) != 0 {
		t.Fatalf("explicit contract exception: %v, %v", g, err)
	}
}

func TestNamedInterfaceProvider(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod": "module example.org/shop\n\ngo 1.27.4\n",
		"ports/api.go": `package ports
type Reader[T any] interface{ Read() T }
type Store interface{ Save() error }
`,
		"ports/child/api.go": "package child\ntype Reader interface{ Read() int }\n",
		"app/api.go": `package app
import (
	"example.org/shop/ports"
	"example.org/shop/ports/child"
)
type Source = ports.Reader[int]
type Reader = ports.Store
func Accept(Source, ports.Reader[string]) {}
func Save(func(Reader)) {}
func Nested(child.Reader) {}
`,
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{
		"app": {
			Dirs: []string{"app"}, Allow: []string{"ports"}, LocalInterfaces: true,
			InterfaceProviders: []string{module + "/ports#Reader"},
		},
		"ports": {Dirs: []string{"ports"}},
	}}
	g, err := Load(c, env)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"example.org/shop/ports.Store", "example.org/shop/ports/child.Reader"}
	if len(g.Findings) != len(want) {
		t.Fatalf("expected only the sibling and child interfaces, got %v", g.Findings)
	}
	for i, f := range g.Findings {
		if f.Rule != "layers.app.localInterfaces" || !strings.Contains(f.Detail, want[i]) {
			t.Errorf("want %s, got %v", want[i], f)
		}
	}
}

func TestConstruction(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod": "module example.org/shop\n\ngo 1.27.4\n",
		"infra/db.go": `package infra
type DB struct{}
func NewDB() (*DB,error){return &DB{},nil}
func Open[T any]() DB{return DB{}}
func News() DB{return DB{}}
func (DB) NewSession() DB{return DB{}}
`,
		"app/use.go": `package app
import data "example.org/shop/infra"
type Alias = data.DB
var value = Alias{}
var ptr = new(data.DB)
var client,_=data.NewDB()
var other=data.Open[string]()
func use(existing data.DB){ _=existing.NewSession(); _=data.News() }
`,
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{
		"app":   {Dirs: []string{"app"}, Allow: []string{"infra"}},
		"infra": {Dirs: []string{"infra"}, ConstructIn: []string{"cmd"}},
		"cmd":   {Dirs: []string{"cmd"}, Allow: []string{"infra"}},
	}}
	g, err := Load(c, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Findings) != 4 {
		t.Fatalf("got %v", g.Findings)
	}
	for i, f := range g.Findings {
		if f.Rule != "layers.infra.constructIn" || f.At.Line != i+4 {
			t.Errorf("unexpected %v", f)
		}
	}
	if err := os.Rename("app", "cmd"); err != nil {
		t.Fatal(err)
	}
	g, err = Load(c, env)
	if err != nil || len(g.Findings) != 0 {
		t.Fatalf("allowed assembly: %v, %v", g, err)
	}
}

func TestPromotedContractFields(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod": "module example.org/shop\n\ngo 1.27.4\n",
		"model/record.go": `package model
import "database/sql"
type payload struct{ Text sql.NullString }
type wrapper struct{ *payload }
type Record struct{ wrapper }
type Hidden struct{ data payload }
type Shadow struct{ payload; Text string }
type other struct{ Text bool }
type Ambiguous struct{ payload; other }
type WithMethod struct{ payload }
func (WithMethod) Text() {}
type cycle struct{ *cycle }
type Recursive struct{ cycle }
`,
		"app/api.go": `package app
import "example.org/shop/model"
func Expose() model.Record { return model.Record{} }
func hidden(model.Hidden) {}
func shadow(model.Shadow) {}
func ambiguous(model.Ambiguous) {}
func method(model.WithMethod) {}
func recursive(model.Recursive) {}
`,
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{
		"app":   {Dirs: []string{"app"}, Allow: []string{"model"}, DenyTypes: []string{"database/sql"}},
		"model": {Dirs: []string{"model"}},
	}}
	g, err := Load(c, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Findings) != 1 || g.Findings[0].At.Line != 3 || !strings.Contains(g.Findings[0].Detail, "database/sql.NullString") {
		t.Fatalf("expected only the promoted Record.Text field, got %v", g.Findings)
	}
}

func TestLocalInterfaceContainers(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod": "module example.org/shop\n\ngo 1.27.4\n",
		"model/port.go": `package model
type Port interface{ Save() error }
type Service struct{ P Port }
`,
		"app/api.go": `package app
import "example.org/shop/model"
type Ports []model.Port
type Recursive map[model.Port]Recursive
func Use(Ports) {}
func Accept(struct{ P *model.Port }) {}
func Walk(Recursive) {}
func Embedded(interface{ model.Port }) {}
func Local(interface{ Save() error }) {}
func Other(model.Service) {}
func Return() Ports { return nil }
`,
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{
		"app":   {Dirs: []string{"app"}, Allow: []string{"model"}, LocalInterfaces: true},
		"model": {Dirs: []string{"model"}},
	}}
	g, err := Load(c, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Findings) != 4 {
		t.Fatalf("expected only container inputs, got %v", g.Findings)
	}
	for i, f := range g.Findings {
		if f.Rule != "layers.app.localInterfaces" || f.At.Line != i+5 || !strings.Contains(f.Detail, module+"/model.Port") {
			t.Errorf("unexpected %v", f)
		}
	}
}

func TestAnonymousContractFields(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod": "module example.org/shop\n\ngo 1.27.4\n",
		"app/api.go": `package app
import "database/sql"
func Use(struct{ value sql.NullString }) {}
type Input struct{ payload struct{ value sql.NullString } }
func Local() { _ = struct{ value sql.NullString }{} }
`,
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{
		"app": {Dirs: []string{"app"}, DenyTypes: []string{"database/sql"}},
	}}
	g, err := Load(c, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Findings) != 2 || g.Findings[0].At.Line != 3 || g.Findings[1].At.Line != 4 {
		t.Fatalf("expected only fields declared in contracts, got %v", g.Findings)
	}
}

func TestCallbackInputs(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod": "module example.org/shop\n\ngo 1.27.4\n",
		"model/port.go": `package model
type Port interface { Save() error }
type Handler func(Port)
`,
		"app/api.go": `package app
import "example.org/shop/model"
type Input struct { Handle func(model.Port) }
func Use(func(model.Port)) {}
func Nested(func(func([]model.Port))) {}
func Method(interface{ Accept(model.Port) }) {}
func Named(model.Handler) {}
type Parenthesized (func(model.Port))
func Factory(func() model.Port) {}
func Build(interface{ Make() model.Port }) {}
type Recursive func(Recursive)
func Repeat(Recursive) {}
`,
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{
		"app":   {Dirs: []string{"app"}, Allow: []string{"model"}, LocalInterfaces: true},
		"model": {Dirs: []string{"model"}},
	}}
	g, err := Load(c, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Findings) != 6 {
		t.Fatalf("expected six callback inputs, got %v", g.Findings)
	}
	for i, f := range g.Findings {
		if f.At.Line != i+3 || f.Rule != "layers.app.localInterfaces" || !strings.Contains(f.Detail, module+"/model.Port") {
			t.Errorf("unexpected %v", f)
		}
	}
}

func TestUnsafeContract(t *testing.T) {
	env := project(t, map[string]string{
		"go.mod": "module example.org/shop\n\ngo 1.27.4\n",
		"model/pointer.go": `package model
import "unsafe"
type Pointer = unsafe.Pointer
`,
		"app/api.go": `package app
import "unsafe"
import "example.org/shop/model"
func Direct(unsafe.Pointer) {}
func Alias() []model.Pointer { return nil }
func Ordinary(*int, uintptr) {}
`,
	})
	c := policy.Config{Module: module, Layers: map[string]policy.Layer{
		"app":   {Dirs: []string{"app"}, Allow: []string{"model"}, DenyTypes: []string{"unsafe"}},
		"model": {Dirs: []string{"model"}},
	}}
	g, err := Load(c, env)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Findings) != 2 {
		t.Fatalf("expected direct and aliased unsafe pointers, got %v", g.Findings)
	}
	for i, f := range g.Findings {
		if f.At.Line != 4+i || !strings.Contains(f.Detail, "unsafe.Pointer") {
			t.Errorf("unexpected %v", f)
		}
	}
}

package packages

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"github.com/s4na/clean-go/internal/policy"
)

// Check declared contracts. Imports and local variables used inside a
// function body alone do not leak a type through its signature.
func (g *Graph) inspectContracts(c policy.Config, pkg string, file *ast.File, info *types.Info, add report) {
	layer := g.Layers[pkg]
	rules := c.Layers[layer]
	if len(rules.DenyTypes) == 0 && !rules.LocalInterfaces {
		return
	}
	check := func(expr ast.Expr, input bool) {
		if len(rules.DenyTypes) > 0 {
			seen := map[string]bool{}
			visitType(info.TypeOf(expr), map[types.Type]bool{}, func(name *types.TypeName) {
				if name.Pkg() == nil {
					return
				}
				path := name.Pkg().Path()
				label := path + "." + name.Name()
				if seen[label] {
					return
				}
				seen[label] = true
				for _, deny := range rules.DenyTypes {
					if path == deny || strings.HasPrefix(path, deny+"/") {
						add(expr.Pos(), "layers."+layer+".denyTypes["+deny+"]", label+" を境界で変換し、層内の型で受け渡してください。")
						break
					}
				}
			})
		}
		if rules.LocalInterfaces && input {
			checkOwner(info.TypeOf(expr), func(owner *types.TypeName) {
				if owner.Pkg() == nil {
					return
				}
				path := owner.Pkg().Path()
				if _, local := g.Layers[path]; local && path != pkg && !slices.Contains(rules.InterfaceProviders, path) {
					add(expr.Pos(), "layers."+layer+".localInterfaces", path+"."+owner.Name()+" のうち必要なメソッドを "+pkg+" で定義してください。")
				}
			})
		}
	}
	fields := func(list *ast.FieldList, input bool) {
		if list != nil {
			for _, f := range list.List {
				check(f.Type, input)
			}
		}
	}
	signature := func(f *ast.FuncType) {
		fields(f.TypeParams, false)
		fields(f.Params, true)
		fields(f.Results, false)
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			signature(d.Type)
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				t, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				fields(t.TypeParams, false)
				switch x := t.Type.(type) {
				case *ast.StructType:
					fields(x.Fields, true)
				case *ast.InterfaceType:
					for _, field := range x.Methods.List {
						if method, ok := field.Type.(*ast.FuncType); ok {
							signature(method)
						} else {
							check(field.Type, true)
						}
					}
				case *ast.FuncType:
					signature(x)
				default:
					check(x, false)
				}
			}
		}
	}
}

// Only the interface accepted by a consumer is an ownership decision.
// Embedded implementation details of arbitrary dependency types are not.
func checkOwner(t types.Type, report func(*types.TypeName)) {
	switch x := types.Unalias(t).(type) {
	case *types.Named:
		if _, ok := x.Underlying().(*types.Interface); ok {
			report(x.Obj())
		}
	case *types.Pointer:
		checkOwner(x.Elem(), report)
	case *types.Slice:
		checkOwner(x.Elem(), report)
	case *types.Array:
		checkOwner(x.Elem(), report)
	case *types.Map:
		checkOwner(x.Key(), report)
		checkOwner(x.Elem(), report)
	case *types.Chan:
		checkOwner(x.Elem(), report)
	}
}

// Follow aliases, type arguments and the public shape of wrappers.
// Recursive types are visited once per declaration.
func visitType(t types.Type, seen map[types.Type]bool, report func(*types.TypeName)) {
	if t == nil || seen[t] {
		return
	}
	seen[t] = true
	visit := func(next types.Type) { visitType(next, seen, report) }
	switch x := t.(type) {
	case *types.Alias:
		report(x.Obj())
		for i := 0; i < x.TypeArgs().Len(); i++ {
			visit(x.TypeArgs().At(i))
		}
		visit(x.Rhs())
	case *types.Named:
		report(x.Obj())
		for i := 0; i < x.TypeArgs().Len(); i++ {
			visit(x.TypeArgs().At(i))
		}
		visit(x.Underlying())
	case *types.Pointer:
		visit(x.Elem())
	case *types.Array:
		visit(x.Elem())
	case *types.Slice:
		visit(x.Elem())
	case *types.Map:
		visit(x.Key())
		visit(x.Elem())
	case *types.Chan:
		visit(x.Elem())
	case *types.Struct:
		for f := range x.Fields() {
			if f.Exported() {
				visit(f.Type())
			}
		}
	case *types.Interface:
		for m := range x.ExplicitMethods() {
			visit(m.Type())
		}
		for e := range x.EmbeddedTypes() {
			visit(e)
		}
	case *types.Signature:
		for i := 0; i < x.Params().Len(); i++ {
			visit(x.Params().At(i).Type())
		}
		for i := 0; i < x.Results().Len(); i++ {
			visit(x.Results().At(i).Type())
		}
	case *types.TypeParam:
		visit(x.Constraint())
	case *types.Union:
		for i := 0; i < x.Len(); i++ {
			visit(x.Term(i).Type())
		}
	}
}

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
						add(expr.Pos(), "layers."+layer+".denyTypes["+deny+"]", "convert "+label+" at the boundary and pass a layer-specific type")
						break
					}
				}
			})
		}
		if rules.LocalInterfaces && input {
			checkOwner(info.TypeOf(expr), map[types.Type]bool{}, func(owner *types.TypeName) {
				if owner.Pkg() == nil {
					return
				}
				path := owner.Pkg().Path()
				if _, local := g.Layers[path]; local && path != pkg && !slices.Contains(rules.InterfaceProviders, path) {
					add(expr.Pos(), "layers."+layer+".localInterfaces", "define the methods you need from "+path+"."+owner.Name()+" in "+pkg)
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
				switch x := ast.Unparen(t.Type).(type) {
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

// Follow named containers, including recursive ones. Named structs own their
// fields, which are checked in the package declaring the struct instead.
func checkOwner(t types.Type, seen map[types.Type]bool, report func(*types.TypeName)) {
	t = types.Unalias(t)
	if t == nil || seen[t] {
		return
	}
	seen[t] = true
	visit := func(next types.Type) { checkOwner(next, seen, report) }
	switch x := t.(type) {
	case *types.Named:
		switch x.Underlying().(type) {
		case *types.Interface:
			report(x.Obj())
		case *types.Struct:
			return
		default:
			visit(x.Underlying())
		}
	case *types.Signature:
		// Only callback inputs are consumed. A factory returning an
		// interface does not accept that interface as a dependency.
		for i := 0; i < x.Params().Len(); i++ {
			visit(x.Params().At(i).Type())
		}
	case *types.Interface:
		for method := range x.ExplicitMethods() {
			visit(method.Type())
		}
		for embedded := range x.EmbeddedTypes() {
			visit(embedded)
		}
	case *types.Struct:
		for f := range x.Fields() {
			visit(f.Type())
		}
	case *types.Pointer:
		visit(x.Elem())
	case *types.Slice:
		visit(x.Elem())
	case *types.Array:
		visit(x.Elem())
	case *types.Map:
		visit(x.Key())
		visit(x.Elem())
	case *types.Chan:
		visit(x.Elem())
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
	case *types.Basic:
		// unsafe.Pointer is the one basic type declared in a package.
		if x.Kind() == types.UnsafePointer {
			report(types.Unsafe.Scope().Lookup("Pointer").(*types.TypeName))
		}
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
		if fields, ok := x.Underlying().(*types.Struct); ok {
			visitFields(x, fields, visit)
		} else {
			visit(x.Underlying())
		}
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
		// These fields are part of the declaration itself. Only named
		// wrappers above have private implementation details to hide.
		for field := range x.Fields() {
			visit(field.Type())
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

// An unexported embedded field can still promote exported fields. Resolve
// each such selector on the original type to skip shadowed or ambiguous names.
func visitFields(root types.Type, fields *types.Struct, visit func(types.Type)) {
	seen := map[*types.Struct]bool{}
	var walk func(*types.Struct)
	walk = func(s *types.Struct) {
		if seen[s] {
			return
		}
		seen[s] = true
		for f := range s.Fields() {
			if f.Exported() {
				if s != fields {
					obj, _, _ := types.LookupFieldOrMethod(root, true, nil, f.Name())
					if obj != f {
						continue
					}
				}
				visit(f.Type())
			} else if f.Embedded() {
				t := types.Unalias(f.Type())
				if p, ok := t.(*types.Pointer); ok {
					t = p.Elem()
				}
				if inner, ok := t.Underlying().(*types.Struct); ok {
					walk(inner)
				}
			}
		}
	}
	walk(fields)
}

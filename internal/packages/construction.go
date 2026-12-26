package packages

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/s4na/clean-go/internal/policy"
)

// Check creation sites, not references to existing instances or arbitrary
// methods returning a value. Constructor names are an explicit convention.
func (g *Graph) inspectConstruction(c policy.Config, layer string, file *ast.File, info *types.Info, add report) {
	ast.Inspect(file, func(node ast.Node) bool {
		var t types.Type
		switch n := node.(type) {
		case *ast.CompositeLit:
			t = info.TypeOf(n)
		case *ast.CallExpr:
			fn := calledObject(n.Fun, info)
			switch f := fn.(type) {
			case *types.Builtin:
				if f.Name() == "new" {
					t = info.TypeOf(n)
				}
			case *types.Func:
				if f.Signature().Recv() != nil || !constructorName(f.Name()) {
					return true
				}
				t = info.TypeOf(n)
				if tuple, ok := t.(*types.Tuple); ok && tuple.Len() > 0 {
					t = tuple.At(0).Type()
				}
			}
		}
		if t == nil {
			return true
		}
		if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
			t = ptr.Elem()
		}
		named, ok := types.Unalias(t).(*types.Named)
		if !ok || named.Obj().Pkg() == nil {
			return true
		}
		if _, ok := named.Underlying().(*types.Struct); !ok {
			return true
		}
		path := named.Obj().Pkg().Path()
		target := g.Layers[path]
		allowed := c.Layers[target].ConstructIn
		if len(allowed) > 0 && target != layer && !slices.Contains(allowed, layer) {
			add(node.Pos(), "layers."+target+".constructIn", "move construction of "+path+"."+named.Obj().Name()+" to "+strings.Join(allowed, " or "))
		}
		return true
	})
}

func calledObject(fn ast.Expr, info *types.Info) types.Object {
	switch x := ast.Unparen(fn).(type) {
	case *ast.SelectorExpr:
		return info.Uses[x.Sel]
	case *ast.Ident:
		return info.Uses[x]
	case *ast.IndexExpr:
		return calledObject(x.X, info)
	case *ast.IndexListExpr:
		return calledObject(x.X, info)
	}
	return nil
}

func constructorName(name string) bool {
	for _, prefix := range []string{"New", "Open"} {
		if rest, ok := strings.CutPrefix(name, prefix); ok {
			next, _ := utf8.DecodeRuneInString(rest)
			return rest == "" || unicode.IsUpper(next) || unicode.IsDigit(next)
		}
	}
	return false
}

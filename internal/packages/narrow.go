package packages

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"
)

// Look for a smaller contract only when the entire use of a parameter is
// visible in its function. A forwarded value may need its full method set.
func (g *Graph) inspectNarrowInterfaces(layer string, file *ast.File, info *types.Info, add report) {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		params := info.Defs[fn.Name].(*types.Func).Signature().Params()
		used := make(map[types.Object]map[string]bool)
		for p := range params.Variables() {
			named, ok := types.Unalias(p.Type()).(*types.Named)
			if !ok || named.Obj().Pkg() == nil {
				continue
			}
			iface, ok := named.Underlying().(*types.Interface)
			if ok && iface.NumMethods() > 1 && g.Layers[named.Obj().Pkg().Path()] != "" {
				used[p] = make(map[string]bool)
			}
		}
		if len(used) == 0 {
			continue
		}
		collectMethods(fn.Body, info, used)
		for p := range params.Variables() {
			methods := used[p]
			if len(methods) == 0 {
				continue
			}
			total := p.Type().Underlying().(*types.Interface).NumMethods()
			if len(methods) < total {
				names := strings.Join(slices.Sorted(maps.Keys(methods)), ", ")
				add(p.Pos(), "layers."+layer+".narrowInterfaces", fmt.Sprintf(
					"%s uses %d of %d methods of %s. Accept a smaller interface with %s.",
					p.Name(), len(methods), total, types.Unalias(p.Type()), names))
			}
		}
	}
}

func collectMethods(body *ast.BlockStmt, info *types.Info, used map[types.Object]map[string]bool) {
	// Identify each parameter by its object so shadowing is harmless.
	methodsOf := func(expr ast.Expr) map[string]bool {
		id, _ := ast.Unparen(expr).(*ast.Ident)
		return used[info.Uses[id]]
	}
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.SelectorExpr:
			if methods := methodsOf(n.X); methods != nil {
				if s := info.Selections[n]; s != nil && s.Kind() == types.MethodVal {
					methods[s.Obj().Name()] = true
					return false
				}
			}
		case *ast.BinaryExpr:
			if n.Op == token.EQL || n.Op == token.NEQ {
				if info.Types[n.X].IsNil() && methodsOf(n.Y) != nil ||
					info.Types[n.Y].IsNil() && methodsOf(n.X) != nil {
					return false
				}
			}
		case *ast.Ident:
			// Selectors and nil checks skipped their children above. Any
			// remaining reference makes the parameter unsafe to narrow.
			delete(used, info.Uses[n])
		}
		return len(used) != 0
	})
}

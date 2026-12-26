package diagnostic

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
)

// ParseFile uses the same inputs as parser.ParseFile. Syntax errors may
// quote literals or follow //line directives. Report physical locations
// only, including when a baseline reparses a previously scanned file.
func ParseFile(set *token.FileSet, name string, src any, mode parser.Mode) (*ast.File, error) {
	base := set.Base()
	file, err := parser.ParseFile(set, name, src, mode)
	if err == nil {
		return file, nil
	}
	if _, ok := errors.AsType[*os.PathError](err); ok {
		return nil, err
	}
	at := token.Position{Filename: name}
	if list, ok := errors.AsType[scanner.ErrorList](err); ok && len(list) > 0 {
		if f := set.File(token.Pos(base)); f != nil {
			at = f.PositionFor(f.Pos(list[0].Pos.Offset), false)
		}
	}
	return nil, fmt.Errorf("%s: cannot parse Go source", at)
}

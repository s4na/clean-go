package source

import (
	"go/ast"
	"go/token"
	"regexp"
	"strconv"
	"strings"
)

// Adapted from s4na/kifu's internal/archlint (MIT). Recognize common SQL
// statement prefixes after optional whitespace and SQL comments.
var sqlStatement = regexp.MustCompile(`(?is)^\s*(?:(?:--[^\n]*\n|/\*.*?\*/)\s*)*(?:` +
	`select\s+(?:.+?\bfrom\b|[0-9*?'":@]|\w+\s*\(|null\b|true\b|false\b)` +
	`|with\s+.+?\b(?:select|update|insert|delete)\b` +
	`|(?:insert(?:\s+or\s+\w+)?|replace)\s+into\b|update\s+.+?\s+set\b|delete\s+from\b` +
	`|(?:create|alter|drop)\s+(?:(?:temp|temporary|unique|virtual)\s+)*(?:table|index|view|trigger)\b` +
	`|pragma\s+\w|vacuum\b)`)

func inspectSQL(file *ast.File, found func(token.Pos)) {
	tags := make(map[*ast.BasicLit]bool)
	// A dynamic expression still needs its subexpressions checked. Remember
	// failed joins to avoid rescanning the same prefix of a long '+' chain.
	dynamic := make(map[*ast.BinaryExpr]bool)
	ast.Inspect(file, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.Field:
			if v.Tag != nil {
				tags[v.Tag] = true
			}
			return true
		case *ast.ImportSpec:
			return false
		case *ast.BasicLit:
			if v.Kind != token.STRING || tags[v] {
				return false
			}
		case *ast.BinaryExpr:
			if v.Op != token.ADD || dynamic[v] {
				return true
			}
		default:
			return true
		}
		var b strings.Builder
		if !appendLiteral(&b, n.(ast.Expr), dynamic) {
			return true
		}
		if sqlStatement.MatchString(b.String()) {
			found(n.Pos())
		}
		return false
	})
}

func appendLiteral(b *strings.Builder, e ast.Expr, dynamic map[*ast.BinaryExpr]bool) bool {
	switch v := ast.Unparen(e).(type) {
	case *ast.BinaryExpr:
		if v.Op != token.ADD || dynamic[v] {
			return false
		}
		if appendLiteral(b, v.X, dynamic) && appendLiteral(b, v.Y, dynamic) {
			return true
		}
		dynamic[v] = true
	case *ast.BasicLit:
		if v.Kind == token.STRING {
			s, err := strconv.Unquote(v.Value)
			b.WriteString(s)
			return err == nil
		}
	}
	return false
}

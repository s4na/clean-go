// Package directives checks the explanations on configured Go line comments.
package directives

import (
	"go/ast"
	"go/token"
	"slices"
	"strings"
	"unicode"
)

// Match only the first token of a line directive. Its arguments do not count
// as an explanation. Report the configured token, never the comment body.
func Inspect(file *ast.File, directives []string, missing func(token.Pos, string)) {
	for _, group := range file.Comments {
		for _, comment := range group.List {
			text, ok := strings.CutPrefix(comment.Text, "//")
			if !ok {
				continue
			}
			name, reason, _ := strings.Cut(text, "//")
			if i := strings.IndexFunc(name, unicode.IsSpace); i >= 0 {
				name = name[:i]
			}
			if slices.Contains(directives, name) && strings.IndexFunc(reason, unicode.IsLetter) < 0 {
				missing(comment.Pos(), name)
			}
		}
	}
}

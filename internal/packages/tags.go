package packages

import (
	"go/ast"
	"reflect"
	"strconv"
)

// Check tags at their declarations, including fields of anonymous structs.
func inspectStructTags(layer string, keys []string, file *ast.File, add report) {
	for node := range ast.Preorder(file) {
		field, ok := node.(*ast.Field)
		if !ok || field.Tag == nil {
			continue
		}
		raw, err := strconv.Unquote(field.Tag.Value)
		if err != nil {
			continue
		}
		for _, key := range keys {
			// A key with an empty value still binds the field to that convention.
			if _, found := reflect.StructTag(raw).Lookup(key); found {
				add(field.Tag.Pos(), "layers."+layer+".denyStructTags["+key+"]",
					"move the "+key+" struct tag to an adapter and map the field at the boundary")
			}
		}
	}
}

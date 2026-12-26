// Package diagnostic describes problems found by Go source and type checks.
package diagnostic

import (
	"fmt"
	"go/token"
)

// A missing location represents a policy entry with no matching source.
type Finding struct {
	At           token.Position
	Rule, Detail string
}

func (f Finding) String() string {
	if !f.At.IsValid() {
		return f.Rule + ": " + f.Detail
	}
	return fmt.Sprintf("%s: %s: %s", f.At, f.Rule, f.Detail)
}

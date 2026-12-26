package stockmem

import (
	"context"
	"maps"
)

// Inventory serves a read-only snapshot of the quantities at construction.
type Inventory struct {
	quantities map[string]int
}

func New(quantities map[string]int) Inventory {
	return Inventory{quantities: maps.Clone(quantities)}
}

func (i Inventory) Quantity(ctx context.Context, sku string) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	return i.quantities[sku], nil
}

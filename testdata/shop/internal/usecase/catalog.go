package usecase

import (
	"context"

	"example.com/shop/internal/domain"
)

type Inventory interface {
	Quantity(ctx context.Context, sku string) (int, error)
}

type Catalog struct {
	Inventory Inventory
}

func (c Catalog) Available(ctx context.Context, sku string) (bool, error) {
	quantity, err := c.Inventory.Quantity(ctx, sku)
	if err != nil {
		return false, err
	}
	return domain.InStock(quantity), nil
}

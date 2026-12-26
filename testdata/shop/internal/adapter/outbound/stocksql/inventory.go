package stocksql

import (
	"context"
	"database/sql"
	"errors"
)

type Inventory struct {
	DB *sql.DB
}

func (i Inventory) Quantity(ctx context.Context, sku string) (int, error) {
	var quantity int
	err := i.DB.QueryRowContext(ctx, "SELECT quantity FROM stock WHERE sku = ?", sku).Scan(&quantity)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return quantity, err
}

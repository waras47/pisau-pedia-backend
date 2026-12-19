package repository

import (
	"context"
	"errors"
	"time"

	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/entity"
)

var (
	ErrOfflineSaleNotFound    = errors.New("offline sale not found")
	ErrOfflineSaleAlreadyVoid = errors.New("offline sale already void")
)

// InsufficientStockError names the product that could not cover the sale.
type InsufficientStockError struct {
	ProductName string
	Available   uint
	Requested   uint
}

func (e *InsufficientStockError) Error() string { return "insufficient stock: " + e.ProductName }

type OfflineSaleRepository interface {
	ListProducts(ctx context.Context) ([]entity.PosProduct, error)
	// Create locks each product, checks and deducts its stock, writes the
	// stock ledger and stores the sale with its items, all in one
	// transaction. sale.SaleNumber is filled from datePrefix
	// ("POS-20261219-") plus the next free counter. Items need ProductID
	// and Quantity, UnitPrice and SortOrder set; Create fills name, SKU,
	// list price and line totals from the locked product rows.
	Create(ctx context.Context, sale *entity.OfflineSale, datePrefix string) error
	// Void marks the sale void and gives every item's stock back.
	Void(ctx context.Context, id, reason string) (*entity.OfflineSale, error)
	GetByID(ctx context.Context, id string) (*entity.OfflineSale, error)
	ListBetween(ctx context.Context, from, to time.Time) ([]entity.OfflineSale, error)
}

package repository

import (
	"context"

	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/entity"
)

type TokopediaStockRepository interface {
	// Apply records one Tokopedia order line and adjusts the matching
	// product's stock in the same transaction. ev.ID, OrderID, SKU, Action
	// and RequestedQty must be set; Apply fills Status, AppliedQty,
	// ProductID and StockAfter. A line already recorded is not applied
	// again: the stored event comes back with Status "duplicate".
	Apply(ctx context.Context, ev *entity.TokopediaStockEvent) error
	ListRecent(ctx context.Context, limit int) ([]entity.TokopediaStockEvent, error)
}

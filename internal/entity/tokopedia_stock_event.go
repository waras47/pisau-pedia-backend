package entity

import "time"

type TokopediaStockAction string

const (
	// TokopediaStockDeduct removes stock for a new Tokopedia order line.
	TokopediaStockDeduct TokopediaStockAction = "deduct"
	// TokopediaStockRestore gives back what a deduct took, when the
	// Tokopedia order is cancelled.
	TokopediaStockRestore TokopediaStockAction = "restore"
)

// Outcome of applying one Tokopedia order line to website stock.
const (
	TokopediaStockApplied         = "applied"
	TokopediaStockPartial         = "partial" // website had less stock than the order asked for
	TokopediaStockDuplicate       = "duplicate"
	TokopediaStockUnknownSKU      = "unknown_sku"
	TokopediaStockNothingToReturn = "nothing_to_restore"
)

type TokopediaStockEvent struct {
	ID           string               `db:"id"`
	OrderID      string               `db:"order_id"`
	SKU          string               `db:"sku"`
	Action       TokopediaStockAction `db:"action"`
	Status       string               `db:"status"`
	RequestedQty uint                 `db:"requested_qty"`
	AppliedQty   uint                 `db:"applied_qty"`
	ProductID    *string              `db:"product_id"`
	StockAfter   *uint                `db:"stock_after"`
	CreatedAt    time.Time            `db:"created_at"`
}

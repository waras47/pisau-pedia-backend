package dto

import (
	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/entity"
	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/usecase"
)

type TokopediaStockLineRequest struct {
	OrderID string `json:"order_id" validate:"required,max=64"`
	SKU     string `json:"sku" validate:"required,max=64"`
	Qty     uint   `json:"qty" validate:"required,min=1,max=1000"`
	Action  string `json:"action" validate:"required,oneof=deduct restore"`
}

type ApplyTokopediaStockRequest struct {
	Lines []TokopediaStockLineRequest `json:"lines" validate:"required,min=1,max=200,dive"`
}

func (r ApplyTokopediaStockRequest) ToLines() []usecase.TokopediaStockLine {
	lines := make([]usecase.TokopediaStockLine, len(r.Lines))
	for i, l := range r.Lines {
		lines[i] = usecase.TokopediaStockLine{
			OrderID: l.OrderID,
			SKU:     l.SKU,
			Qty:     l.Qty,
			Action:  entity.TokopediaStockAction(l.Action),
		}
	}
	return lines
}

type TokopediaStockEventResponse struct {
	OrderID      string  `json:"order_id"`
	SKU          string  `json:"sku"`
	Action       string  `json:"action"`
	Status       string  `json:"status"`
	RequestedQty uint    `json:"requested_qty"`
	AppliedQty   uint    `json:"applied_qty"`
	ProductID    *string `json:"product_id"`
	StockAfter   *uint   `json:"stock_after"`
	CreatedAt    string  `json:"created_at,omitempty"`
}

func ToTokopediaStockEventResponses(events []entity.TokopediaStockEvent) []TokopediaStockEventResponse {
	out := make([]TokopediaStockEventResponse, len(events))
	for i, e := range events {
		out[i] = TokopediaStockEventResponse{
			OrderID:      e.OrderID,
			SKU:          e.SKU,
			Action:       string(e.Action),
			Status:       e.Status,
			RequestedQty: e.RequestedQty,
			AppliedQty:   e.AppliedQty,
			ProductID:    e.ProductID,
			StockAfter:   e.StockAfter,
		}
		if !e.CreatedAt.IsZero() {
			out[i].CreatedAt = e.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		}
	}
	return out
}

package dto

import (
	"time"

	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/entity"
	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/usecase"
)

type OfflineSaleItemRequest struct {
	ProductID string `json:"product_id" validate:"required,max=36"`
	Quantity  uint   `json:"quantity" validate:"required,min=1,max=1000"`
	UnitPrice int64  `json:"unit_price" validate:"min=0,max=100000000000"`
}

type CreateOfflineSaleRequest struct {
	Items         []OfflineSaleItemRequest `json:"items" validate:"required,min=1,max=100,dive"`
	Discount      int64                    `json:"discount" validate:"min=0"`
	PaymentMethod string                   `json:"payment_method" validate:"required,oneof=cash transfer qris card"`
	AmountPaid    int64                    `json:"amount_paid" validate:"min=0"`
	CustomerName  string                   `json:"customer_name" validate:"max=120"`
	CustomerPhone string                   `json:"customer_phone" validate:"max=32"`
	Note          string                   `json:"note" validate:"max=2000"`
}

func (r CreateOfflineSaleRequest) ToInput(createdBy string) usecase.CreateOfflineSaleInput {
	items := make([]usecase.OfflineSaleItemInput, len(r.Items))
	for i, it := range r.Items {
		items[i] = usecase.OfflineSaleItemInput{ProductID: it.ProductID, Quantity: it.Quantity, UnitPrice: it.UnitPrice}
	}
	return usecase.CreateOfflineSaleInput{
		Items:         items,
		Discount:      r.Discount,
		PaymentMethod: r.PaymentMethod,
		AmountPaid:    r.AmountPaid,
		CustomerName:  r.CustomerName,
		CustomerPhone: r.CustomerPhone,
		Note:          r.Note,
		CreatedBy:     createdBy,
	}
}

type VoidOfflineSaleRequest struct {
	Reason string `json:"reason" validate:"required,max=255"`
}

type PosProductResponse struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	SKU      *string `json:"sku"`
	Price    int64   `json:"price"`
	Stock    uint    `json:"stock"`
	IsActive bool    `json:"is_active"`
	Image    *string `json:"image"`
}

func ToPosProductResponses(products []entity.PosProduct) []PosProductResponse {
	out := make([]PosProductResponse, len(products))
	for i, p := range products {
		out[i] = PosProductResponse(p)
	}
	return out
}

type OfflineSaleItemResponse struct {
	ProductID   *string `json:"product_id"`
	SKU         string  `json:"sku"`
	ProductName string  `json:"product_name"`
	ListPrice   int64   `json:"list_price"`
	UnitPrice   int64   `json:"unit_price"`
	Quantity    uint    `json:"quantity"`
	LineTotal   int64   `json:"line_total"`
}

type OfflineSaleResponse struct {
	ID            string                    `json:"id"`
	SaleNumber    string                    `json:"sale_number"`
	Status        string                    `json:"status"`
	Subtotal      int64                     `json:"subtotal"`
	Discount      int64                     `json:"discount"`
	Total         int64                     `json:"total"`
	PaymentMethod string                    `json:"payment_method"`
	AmountPaid    int64                     `json:"amount_paid"`
	ChangeDue     int64                     `json:"change_due"`
	CustomerName  *string                   `json:"customer_name"`
	CustomerPhone *string                   `json:"customer_phone"`
	Note          *string                   `json:"note"`
	VoidReason    *string                   `json:"void_reason"`
	VoidedAt      *string                   `json:"voided_at"`
	CreatedAt     string                    `json:"created_at"`
	Items         []OfflineSaleItemResponse `json:"items"`
}

func ToOfflineSaleResponse(s *entity.OfflineSale) OfflineSaleResponse {
	items := make([]OfflineSaleItemResponse, len(s.Items))
	for i, it := range s.Items {
		items[i] = OfflineSaleItemResponse{
			ProductID: it.ProductID, SKU: it.SKU, ProductName: it.ProductName,
			ListPrice: it.ListPrice, UnitPrice: it.UnitPrice, Quantity: it.Quantity, LineTotal: it.LineTotal,
		}
	}
	res := OfflineSaleResponse{
		ID: s.ID, SaleNumber: s.SaleNumber, Status: string(s.Status),
		Subtotal: s.Subtotal, Discount: s.Discount, Total: s.Total,
		PaymentMethod: s.PaymentMethod, AmountPaid: s.AmountPaid, ChangeDue: s.ChangeDue,
		CustomerName: s.CustomerName, CustomerPhone: s.CustomerPhone, Note: s.Note,
		VoidReason: s.VoidReason, CreatedAt: s.CreatedAt.UTC().Format(time.RFC3339), Items: items,
	}
	if s.VoidedAt != nil {
		v := s.VoidedAt.UTC().Format(time.RFC3339)
		res.VoidedAt = &v
	}
	return res
}

type OfflineSaleDayResponse struct {
	Date     string                `json:"date"`
	Count    int                   `json:"count"`
	Total    int64                 `json:"total"`
	ByMethod map[string]int64      `json:"by_method"`
	Voided   int                   `json:"voided"`
	Sales    []OfflineSaleResponse `json:"sales"`
}

// ToOfflineSaleDayResponse totals completed sales only; void ones are listed but not counted.
func ToOfflineSaleDayResponse(d *usecase.OfflineSaleDay) OfflineSaleDayResponse {
	res := OfflineSaleDayResponse{Date: d.Date, ByMethod: map[string]int64{}, Sales: make([]OfflineSaleResponse, len(d.Sales))}
	for i := range d.Sales {
		s := &d.Sales[i]
		res.Sales[i] = ToOfflineSaleResponse(s)
		if s.Status == entity.OfflineSaleVoid {
			res.Voided++
			continue
		}
		res.Count++
		res.Total += s.Total
		res.ByMethod[s.PaymentMethod] += s.Total
	}
	return res
}

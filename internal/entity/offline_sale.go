package entity

import "time"

type OfflineSaleStatus string

const (
	OfflineSaleCompleted OfflineSaleStatus = "completed"
	OfflineSaleVoid      OfflineSaleStatus = "void"
)

// OfflineSale is an in-person sale recorded by the admin at the POS page.
// Amounts are whole Rupiah.
type OfflineSale struct {
	ID            string            `db:"id"`
	SaleNumber    string            `db:"sale_number"`
	Status        OfflineSaleStatus `db:"status"`
	Subtotal      int64             `db:"subtotal"`
	Discount      int64             `db:"discount"`
	Total         int64             `db:"total"`
	PaymentMethod string            `db:"payment_method"`
	AmountPaid    int64             `db:"amount_paid"`
	ChangeDue     int64             `db:"change_due"`
	CustomerName  *string           `db:"customer_name"`
	CustomerPhone *string           `db:"customer_phone"`
	Note          *string           `db:"note"`
	VoidReason    *string           `db:"void_reason"`
	VoidedAt      *time.Time        `db:"voided_at"`
	CreatedBy     *string           `db:"created_by"`
	CreatedAt     time.Time         `db:"created_at"`
	UpdatedAt     time.Time         `db:"updated_at"`

	Items []OfflineSaleItem `db:"-"`
}

type OfflineSaleItem struct {
	ID          string  `db:"id"`
	SaleID      string  `db:"sale_id"`
	ProductID   *string `db:"product_id"`
	SKU         string  `db:"sku"`
	ProductName string  `db:"product_name"`
	ListPrice   int64   `db:"list_price"` // website price at sale time
	UnitPrice   int64   `db:"unit_price"` // price actually charged
	Quantity    uint    `db:"quantity"`
	LineTotal   int64   `db:"line_total"`
	SortOrder   uint    `db:"sort_order"`
}

// PosProduct is the slim product row the POS page searches and sells from;
// inactive products are included so drafts can still be sold in person.
type PosProduct struct {
	ID       string  `db:"id"`
	Name     string  `db:"name"`
	SKU      *string `db:"sku"`
	Price    int64   `db:"price"`
	Stock    uint    `db:"stock"`
	IsActive bool    `db:"is_active"`
	Image    *string `db:"image"`
}

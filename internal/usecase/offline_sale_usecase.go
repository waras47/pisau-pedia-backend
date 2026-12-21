package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/entity"
	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/repository"
)

var (
	ErrPosEmptySale       = errors.New("sale must have at least one item")
	ErrPosDiscountTooHigh = errors.New("discount is larger than the subtotal")
	ErrPosUnderpaid       = errors.New("amount paid is less than the total")
)

// wib is Indonesia's western time zone; sale numbers and daily lists follow
// the shop's calendar day, not UTC. A fixed zone avoids needing tzdata.
var wib = time.FixedZone("WIB", 7*60*60)

// OfflineSaleUsecase records in-person (walk-in) sales from the admin POS
// page. Each sale deducts website stock; n8n then copies website stock to
// the marketplaces.
type OfflineSaleUsecase struct {
	repo   repository.OfflineSaleRepository
	notify SaleNotifier
	now    func() time.Time
}

// SaleNotifier posts an event to the shop's Telegram group (best effort,
// asynchronous). *ordernotify.Client satisfies it; nil disables notices.
type SaleNotifier interface {
	Send(event string, order any)
}

func NewOfflineSaleUsecase(repo repository.OfflineSaleRepository, notify SaleNotifier) *OfflineSaleUsecase {
	return &OfflineSaleUsecase{repo: repo, notify: notify, now: time.Now}
}

var posPaymentLabels = map[string]string{"cash": "Tunai", "transfer": "Transfer", "qris": "QRIS", "card": "Kartu"}

// notifySale sends a POS event in the payload shape the n8n order webhook
// reads ("order_id", "items", "total", ...).
func (u *OfflineSaleUsecase) notifySale(event string, s *entity.OfflineSale) {
	if u.notify == nil || s == nil {
		return
	}
	items := make([]map[string]any, len(s.Items))
	for i, it := range s.Items {
		items[i] = map[string]any{"name": it.ProductName, "qty": it.Quantity, "price": it.UnitPrice}
	}
	order := map[string]any{
		"order_id":       s.SaleNumber,
		"items":          items,
		"subtotal":       s.Subtotal,
		"discount":       s.Discount,
		"total":          s.Total,
		"payment_method": posPaymentLabels[s.PaymentMethod],
		"customer":       map[string]any{"name": deref(s.CustomerName), "phone": deref(s.CustomerPhone)},
	}
	if s.Note != nil {
		order["notes"] = *s.Note
	}
	if s.VoidReason != nil {
		order["status_message"] = "Alasan batal: " + *s.VoidReason
	}
	u.notify.Send(event, order)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

type OfflineSaleItemInput struct {
	ProductID string
	Quantity  uint
	UnitPrice int64
}

type CreateOfflineSaleInput struct {
	Items         []OfflineSaleItemInput
	Discount      int64
	PaymentMethod string
	AmountPaid    int64
	CustomerName  string
	CustomerPhone string
	Note          string
	CreatedBy     string
}

func optionalString(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func (u *OfflineSaleUsecase) ListProducts(ctx context.Context) ([]entity.PosProduct, error) {
	return u.repo.ListProducts(ctx)
}

func (u *OfflineSaleUsecase) Create(ctx context.Context, in CreateOfflineSaleInput) (*entity.OfflineSale, error) {
	// The same product added twice becomes one line: the stock ledger
	// records one deduct per product per sale.
	var items []entity.OfflineSaleItem
	seen := map[string]int{}
	var subtotal int64
	for _, it := range in.Items {
		id := strings.TrimSpace(it.ProductID)
		if id == "" || it.Quantity == 0 {
			continue
		}
		if i, ok := seen[id]; ok {
			// Keep one price per product; the later line's price wins.
			subtotal -= items[i].UnitPrice * int64(items[i].Quantity)
			items[i].Quantity += it.Quantity
			items[i].UnitPrice = it.UnitPrice
			subtotal += items[i].UnitPrice * int64(items[i].Quantity)
			continue
		}
		pid := id
		seen[id] = len(items)
		items = append(items, entity.OfflineSaleItem{
			ID:        uuid.New().String(),
			ProductID: &pid,
			Quantity:  it.Quantity,
			UnitPrice: it.UnitPrice,
			SortOrder: uint(len(items)),
		})
		subtotal += it.UnitPrice * int64(it.Quantity)
	}
	if len(items) == 0 {
		return nil, ErrPosEmptySale
	}
	if in.Discount > subtotal {
		return nil, ErrPosDiscountTooHigh
	}
	total := subtotal - in.Discount

	paid := in.AmountPaid
	var change int64
	if in.PaymentMethod == "cash" {
		if paid == 0 {
			paid = total // exact amount
		}
		if paid < total {
			return nil, ErrPosUnderpaid
		}
		change = paid - total
	} else {
		paid = total
	}

	sale := &entity.OfflineSale{
		Status:        entity.OfflineSaleCompleted,
		Subtotal:      subtotal,
		Discount:      in.Discount,
		Total:         total,
		PaymentMethod: in.PaymentMethod,
		AmountPaid:    paid,
		ChangeDue:     change,
		CustomerName:  optionalString(in.CustomerName),
		CustomerPhone: optionalString(in.CustomerPhone),
		Note:          optionalString(in.Note),
		CreatedBy:     optionalString(in.CreatedBy),
		Items:         items,
	}
	prefix := "POS-" + u.now().In(wib).Format("20060102") + "-"

	var err error
	for attempt := 0; attempt < 3; attempt++ {
		sale.ID = uuid.New().String()
		err = u.repo.Create(ctx, sale, prefix)
		if !errors.Is(err, repository.ErrDuplicateEntry) {
			break
		}
		// Another sale took the same number at the same moment; try the next.
	}
	if err != nil {
		return nil, err
	}
	u.notifySale("pos_sale", sale)
	return sale, nil
}

func (u *OfflineSaleUsecase) Void(ctx context.Context, id, reason string) (*entity.OfflineSale, error) {
	sale, err := u.repo.Void(ctx, id, strings.TrimSpace(reason))
	if err == nil {
		u.notifySale("pos_void", sale)
	}
	return sale, err
}

func (u *OfflineSaleUsecase) GetByID(ctx context.Context, id string) (*entity.OfflineSale, error) {
	return u.repo.GetByID(ctx, id)
}

type OfflineSaleDay struct {
	Date  string
	Sales []entity.OfflineSale
}

// ListDay returns the sales of one WIB calendar day ("2006-01-02"; empty = today).
func (u *OfflineSaleUsecase) ListDay(ctx context.Context, date string) (*OfflineSaleDay, error) {
	var day time.Time
	if date == "" {
		n := u.now().In(wib)
		day = time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, wib)
	} else {
		d, err := time.ParseInLocation("2006-01-02", date, wib)
		if err != nil {
			return nil, err
		}
		day = d
	}
	sales, err := u.repo.ListBetween(ctx, day, day.AddDate(0, 0, 1))
	if err != nil {
		return nil, err
	}
	return &OfflineSaleDay{Date: day.Format("2006-01-02"), Sales: sales}, nil
}

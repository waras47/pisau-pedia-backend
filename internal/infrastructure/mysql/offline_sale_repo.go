package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/entity"
	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/repository"
)

type offlineSaleRepository struct {
	db *sqlx.DB
}

func NewOfflineSaleRepository(db *sqlx.DB) repository.OfflineSaleRepository {
	return &offlineSaleRepository{db: db}
}

func (r *offlineSaleRepository) ListProducts(ctx context.Context) ([]entity.PosProduct, error) {
	products := []entity.PosProduct{}
	err := r.db.SelectContext(ctx, &products, `
		SELECT p.id, p.name, p.sku, p.price, p.stock, p.is_active,
			(SELECT pi.url FROM product_images pi WHERE pi.product_id = p.id ORDER BY pi.sort_order LIMIT 1) AS image
		FROM products p
		ORDER BY p.is_active DESC, p.name ASC`)
	return products, err
}

// posLedgerSKU is the SKU written to the stock ledger; products without a
// SKU fall back to their id so the ledger's unique key still holds.
func posLedgerSKU(sku *string, productID string) string {
	if sku != nil && strings.TrimSpace(*sku) != "" {
		return strings.TrimSpace(*sku)
	}
	return productID
}

func (r *offlineSaleRepository) Create(ctx context.Context, sale *entity.OfflineSale, datePrefix string) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	// Lock products in a fixed order so two sales sharing products cannot deadlock.
	order := make([]int, len(sale.Items))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool { return *sale.Items[order[a]].ProductID < *sale.Items[order[b]].ProductID })

	type locked struct {
		ID    string  `db:"id"`
		Name  string  `db:"name"`
		SKU   *string `db:"sku"`
		Price int64   `db:"price"`
		Stock uint    `db:"stock"`
	}
	stockAfter := make([]uint, len(sale.Items))
	for _, idx := range order {
		it := &sale.Items[idx]
		var p locked
		err := tx.GetContext(ctx, &p, `SELECT id, name, sku, price, stock FROM products WHERE id = ? FOR UPDATE`, *it.ProductID)
		if errors.Is(err, sql.ErrNoRows) {
			return repository.ErrProductNotFound
		}
		if err != nil {
			return err
		}
		if p.Stock < it.Quantity {
			return &repository.InsufficientStockError{ProductName: p.Name, Available: p.Stock, Requested: it.Quantity}
		}
		it.ProductName = p.Name
		it.SKU = posLedgerSKU(p.SKU, p.ID)
		it.ListPrice = p.Price
		stockAfter[idx] = p.Stock - it.Quantity
		if _, err := tx.ExecContext(ctx, `UPDATE products SET stock = ? WHERE id = ?`, stockAfter[idx], p.ID); err != nil {
			return err
		}
	}

	// Next counter for today's prefix. The unique key on sale_number turns a
	// concurrent sale taking the same number into ErrDuplicateEntry, which
	// the usecase retries.
	var last sql.NullString
	err = tx.GetContext(ctx, &last,
		`SELECT MAX(sale_number) FROM offline_sales WHERE sale_number LIKE ?`, datePrefix+"%")
	if err != nil {
		return err
	}
	next := 1
	if last.Valid {
		if n, err := strconv.Atoi(strings.TrimPrefix(last.String, datePrefix)); err == nil {
			next = n + 1
		}
	}
	sale.SaleNumber = fmt.Sprintf("%s%03d", datePrefix, next)

	_, err = tx.NamedExecContext(ctx, `
		INSERT INTO offline_sales
			(id, sale_number, status, subtotal, discount, total, payment_method, amount_paid, change_due,
			 customer_name, customer_phone, note, created_by)
		VALUES
			(:id, :sale_number, :status, :subtotal, :discount, :total, :payment_method, :amount_paid, :change_due,
			 :customer_name, :customer_phone, :note, :created_by)`, sale)
	if err != nil {
		return mapDuplicate(err)
	}
	for i := range sale.Items {
		it := &sale.Items[i]
		it.SaleID = sale.ID
		it.LineTotal = it.UnitPrice * int64(it.Quantity)
		if _, err := tx.NamedExecContext(ctx, `
			INSERT INTO offline_sale_items
				(id, sale_id, product_id, sku, product_name, list_price, unit_price, quantity, line_total, sort_order)
			VALUES
				(:id, :sale_id, :product_id, :sku, :product_name, :list_price, :unit_price, :quantity, :line_total, :sort_order)`, it); err != nil {
			return err
		}
		if err := insertPosLedger(ctx, tx, sale.SaleNumber, it, entity.TokopediaStockDeduct, stockAfter[i]); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	saved, err := r.GetByID(ctx, sale.ID)
	if err == nil {
		*sale = *saved
	}
	return nil
}

func (r *offlineSaleRepository) Void(ctx context.Context, id, reason string) (*entity.OfflineSale, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	var sale entity.OfflineSale
	err = tx.GetContext(ctx, &sale, `SELECT * FROM offline_sales WHERE id = ? FOR UPDATE`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, repository.ErrOfflineSaleNotFound
	}
	if err != nil {
		return nil, err
	}
	if sale.Status == entity.OfflineSaleVoid {
		return nil, repository.ErrOfflineSaleAlreadyVoid
	}
	items := []entity.OfflineSaleItem{}
	if err := tx.SelectContext(ctx, &items,
		`SELECT * FROM offline_sale_items WHERE sale_id = ? ORDER BY product_id`, id); err != nil {
		return nil, err
	}
	for i := range items {
		it := &items[i]
		if it.ProductID == nil {
			continue // product was deleted since; nothing to give stock back to
		}
		var stock uint
		err := tx.GetContext(ctx, &stock, `SELECT stock FROM products WHERE id = ? FOR UPDATE`, *it.ProductID)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		after := stock + it.Quantity
		if _, err := tx.ExecContext(ctx, `UPDATE products SET stock = ? WHERE id = ?`, after, *it.ProductID); err != nil {
			return nil, err
		}
		if err := insertPosLedger(ctx, tx, sale.SaleNumber, it, entity.TokopediaStockRestore, after); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx,
		`UPDATE offline_sales SET status = 'void', void_reason = ?, voided_at = UTC_TIMESTAMP() WHERE id = ?`,
		reason, id); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetByID(ctx, id)
}

func insertPosLedger(ctx context.Context, tx *sqlx.Tx, saleNumber string, it *entity.OfflineSaleItem, action entity.TokopediaStockAction, stockAfter uint) error {
	ev := entity.TokopediaStockEvent{
		ID:           uuid.New().String(),
		OrderID:      "pos:" + saleNumber,
		SKU:          it.SKU,
		Action:       action,
		Status:       entity.TokopediaStockApplied,
		RequestedQty: it.Quantity,
		AppliedQty:   it.Quantity,
		ProductID:    it.ProductID,
		StockAfter:   &stockAfter,
	}
	_, err := tx.NamedExecContext(ctx, `
		INSERT INTO tokopedia_stock_events
			(id, order_id, sku, action, status, requested_qty, applied_qty, product_id, stock_after)
		VALUES
			(:id, :order_id, :sku, :action, :status, :requested_qty, :applied_qty, :product_id, :stock_after)`, ev)
	return err
}

func mapDuplicate(err error) error {
	var mysqlErr *mysqldriver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
		return repository.ErrDuplicateEntry
	}
	return err
}

func (r *offlineSaleRepository) GetByID(ctx context.Context, id string) (*entity.OfflineSale, error) {
	var sale entity.OfflineSale
	err := r.db.GetContext(ctx, &sale, `SELECT * FROM offline_sales WHERE id = ?`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, repository.ErrOfflineSaleNotFound
	}
	if err != nil {
		return nil, err
	}
	sales := []entity.OfflineSale{sale}
	if err := r.attachItems(ctx, sales); err != nil {
		return nil, err
	}
	return &sales[0], nil
}

func (r *offlineSaleRepository) ListBetween(ctx context.Context, from, to time.Time) ([]entity.OfflineSale, error) {
	sales := []entity.OfflineSale{}
	err := r.db.SelectContext(ctx, &sales,
		`SELECT * FROM offline_sales WHERE created_at >= ? AND created_at < ? ORDER BY created_at DESC`,
		from.UTC(), to.UTC())
	if err != nil {
		return nil, err
	}
	return sales, r.attachItems(ctx, sales)
}

func (r *offlineSaleRepository) attachItems(ctx context.Context, sales []entity.OfflineSale) error {
	if len(sales) == 0 {
		return nil
	}
	ids := make([]string, len(sales))
	pos := make(map[string]int, len(sales))
	for i, s := range sales {
		ids[i] = s.ID
		pos[s.ID] = i
		sales[i].Items = []entity.OfflineSaleItem{}
	}
	query, args, err := sqlx.In(`SELECT * FROM offline_sale_items WHERE sale_id IN (?) ORDER BY sort_order`, ids)
	if err != nil {
		return err
	}
	items := []entity.OfflineSaleItem{}
	if err := r.db.SelectContext(ctx, &items, r.db.Rebind(query), args...); err != nil {
		return err
	}
	for _, it := range items {
		i := pos[it.SaleID]
		sales[i].Items = append(sales[i].Items, it)
	}
	return nil
}

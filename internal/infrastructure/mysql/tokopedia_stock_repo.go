package mysql

import (
	"context"
	"database/sql"
	"errors"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/entity"
	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/repository"
)

type tokopediaStockRepository struct {
	db *sqlx.DB
}

func NewTokopediaStockRepository(db *sqlx.DB) repository.TokopediaStockRepository {
	return &tokopediaStockRepository{db: db}
}

func (r *tokopediaStockRepository) Apply(ctx context.Context, ev *entity.TokopediaStockEvent) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit

	if dup, err := findStockEvent(ctx, tx, ev.OrderID, ev.SKU, ev.Action); err != nil {
		return err
	} else if dup != nil {
		*ev = *dup
		ev.Status = entity.TokopediaStockDuplicate
		return nil
	}

	var product struct {
		ID    string `db:"id"`
		Stock uint   `db:"stock"`
	}
	// FOR UPDATE serialises every adjustment of this product, including
	// website checkouts, so the read-modify-write below cannot interleave.
	err = tx.GetContext(ctx, &product, `SELECT id, stock FROM products WHERE sku = ? FOR UPDATE`, ev.SKU)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		ev.Status = entity.TokopediaStockUnknownSKU
		ev.AppliedQty = 0
	case err != nil:
		return err
	default:
		newStock := product.Stock
		switch ev.Action {
		case entity.TokopediaStockDeduct:
			ev.AppliedQty = min(ev.RequestedQty, product.Stock)
			newStock = product.Stock - ev.AppliedQty
			ev.Status = entity.TokopediaStockApplied
			if ev.AppliedQty < ev.RequestedQty {
				ev.Status = entity.TokopediaStockPartial
			}
		case entity.TokopediaStockRestore:
			// Give back only what the matching deduct actually took: a
			// cancelled order that never reduced stock must not add any.
			deduct, err := findStockEvent(ctx, tx, ev.OrderID, ev.SKU, entity.TokopediaStockDeduct)
			if err != nil {
				return err
			}
			var deducted uint
			if deduct != nil {
				deducted = deduct.AppliedQty
			}
			ev.AppliedQty = min(ev.RequestedQty, deducted)
			newStock = product.Stock + ev.AppliedQty
			ev.Status = entity.TokopediaStockApplied
			if ev.AppliedQty == 0 {
				ev.Status = entity.TokopediaStockNothingToReturn
			}
		default:
			return errors.New("unknown tokopedia stock action")
		}

		if ev.AppliedQty > 0 {
			if _, err := tx.ExecContext(ctx, `UPDATE products SET stock = ? WHERE id = ?`, newStock, product.ID); err != nil {
				return err
			}
		}
		id := product.ID
		ev.ProductID = &id
		ev.StockAfter = &newStock
	}

	_, err = tx.NamedExecContext(ctx, `
		INSERT INTO tokopedia_stock_events
			(id, order_id, sku, action, status, requested_qty, applied_qty, product_id, stock_after)
		VALUES
			(:id, :order_id, :sku, :action, :status, :requested_qty, :applied_qty, :product_id, :stock_after)
	`, ev)
	if err != nil {
		var mysqlErr *mysqldriver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			// A concurrent request recorded the same line first; rolling
			// back undoes this one's stock change.
			return repository.ErrDuplicateEntry
		}
		return err
	}
	return tx.Commit()
}

func (r *tokopediaStockRepository) ListRecent(ctx context.Context, limit int) ([]entity.TokopediaStockEvent, error) {
	events := []entity.TokopediaStockEvent{}
	err := r.db.SelectContext(ctx, &events,
		`SELECT * FROM tokopedia_stock_events ORDER BY created_at DESC LIMIT ?`, limit)
	return events, err
}

func findStockEvent(ctx context.Context, tx *sqlx.Tx, orderID, sku string, action entity.TokopediaStockAction) (*entity.TokopediaStockEvent, error) {
	var ev entity.TokopediaStockEvent
	err := tx.GetContext(ctx, &ev,
		`SELECT * FROM tokopedia_stock_events WHERE order_id = ? AND sku = ? AND action = ?`,
		orderID, sku, action)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ev, nil
}

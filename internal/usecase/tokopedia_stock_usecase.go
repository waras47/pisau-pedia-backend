package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/entity"
	"github.com/pisaupediaprojek/pisau-pedia-backend/internal/repository"
)

// TokopediaStockUsecase applies Tokopedia (TikTok Shop) order lines, sent by
// the n8n sync, to website stock: a new order deducts, a cancelled one
// restores. Website stock is the master; n8n then copies it to Tokopedia.
type TokopediaStockUsecase struct {
	repo repository.TokopediaStockRepository
}

func NewTokopediaStockUsecase(repo repository.TokopediaStockRepository) *TokopediaStockUsecase {
	return &TokopediaStockUsecase{repo: repo}
}

type TokopediaStockLine struct {
	OrderID string
	SKU     string
	Qty     uint
	Action  entity.TokopediaStockAction
}

func (u *TokopediaStockUsecase) Apply(ctx context.Context, lines []TokopediaStockLine) ([]entity.TokopediaStockEvent, error) {
	results := make([]entity.TokopediaStockEvent, 0, len(lines))
	for _, l := range lines {
		ev := entity.TokopediaStockEvent{
			ID:           uuid.New().String(),
			OrderID:      strings.TrimSpace(l.OrderID),
			SKU:          strings.TrimSpace(l.SKU),
			Action:       l.Action,
			RequestedQty: l.Qty,
		}
		err := u.repo.Apply(ctx, &ev)
		if errors.Is(err, repository.ErrDuplicateEntry) {
			// Lost a race with a concurrent request for the same line;
			// the retry finds that request's record and reports it.
			ev.ID = uuid.New().String()
			err = u.repo.Apply(ctx, &ev)
		}
		if err != nil {
			return results, err
		}
		results = append(results, ev)
	}
	return results, nil
}

func (u *TokopediaStockUsecase) ListRecent(ctx context.Context, limit int) ([]entity.TokopediaStockEvent, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	return u.repo.ListRecent(ctx, limit)
}

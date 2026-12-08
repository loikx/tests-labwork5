package storage

import (
	"context"
	"fmt"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

type usageTransaction struct {
	code    string
	saved   []usageRecord
	pending []usageRecord
}

func (tx *usageTransaction) GetUsage(ctx context.Context, code, userID string) (model.Usage, error) {
	if err := tx.check(ctx, code); err != nil {
		return nil, err
	}
	saved := summarize(tx.saved, code, userID)
	pending := summarize(tx.pending, code, userID)
	return usage{total: saved.total + pending.total, usedByUser: saved.usedByUser || pending.usedByUser}, nil
}

func (tx *usageTransaction) RecordSuccess(ctx context.Context, code, userID, orderID string) error {
	if err := tx.check(ctx, code); err != nil {
		return err
	}
	tx.pending = append(tx.pending, usageRecord{Code: code, UserID: userID, OrderID: orderID})
	return nil
}

func (tx *usageTransaction) check(ctx context.Context, code string) error {
	if code != tx.code {
		return fmt.Errorf("promo code %q is outside the transaction for %q", code, tx.code)
	}
	return ctx.Err()
}

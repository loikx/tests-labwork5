package repository

import (
	"context"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

type UsageReader interface {
	GetUsage(ctx context.Context, code, userID string) (model.Usage, error)
}

type UsageRecorder interface {
	RecordSuccess(ctx context.Context, code, userID, orderID string) error
}

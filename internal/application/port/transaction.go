package port

import (
	"context"

	"github.com/loikx/tests-labwork5/internal/domain/repository"
)

type Operation func(ctx context.Context, reader repository.UsageReader, recorder repository.UsageRecorder) error

type UsageTransaction interface {
	// Do serializes usage checks and writes for the same promo code.
	// Writes are committed only if both the operation and the transaction succeed.
	Do(ctx context.Context, code string, operation Operation) error
}

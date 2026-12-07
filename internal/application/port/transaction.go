package port

import (
	"context"

	"github.com/loikx/tests-labwork5/internal/domain/repository"
)

type Operation func(ctx context.Context, reader repository.UsageReader, recorder repository.UsageRecorder) error

type UsageTransaction interface {
	Do(ctx context.Context, code string, operation Operation) error
}

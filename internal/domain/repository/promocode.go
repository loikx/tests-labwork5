package repository

import (
	"context"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

type PromoCodeRepository interface {
	FindByCode(ctx context.Context, code string) (model.PromoCode, error)
}

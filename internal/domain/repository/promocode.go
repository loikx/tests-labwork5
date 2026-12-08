package repository

import (
	"context"
	"errors"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

var ErrPromoCodeNotFound = errors.New("promo code not found")

type PromoCodeRepository interface {
	// FindByCode returns ErrPromoCodeNotFound when the code does not exist.
	FindByCode(ctx context.Context, code string) (model.PromoCode, error)
}

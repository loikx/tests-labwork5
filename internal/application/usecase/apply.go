package usecase

import (
	"context"

	"github.com/loikx/tests-labwork5/internal/application/port"
	"github.com/loikx/tests-labwork5/internal/domain/repository"
)

type ApplyPromoCode interface {
	Apply(ctx context.Context, code, userID, orderID string) (ApplyResult, error)
}

func NewApplyPromoCode(promos repository.PromoCodeRepository, usages port.UsageTransaction, pricing port.PricingService, clock port.Clock) ApplyPromoCode {
	return nil
}

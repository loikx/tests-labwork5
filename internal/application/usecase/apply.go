package usecase

import (
	"context"
	"errors"

	"github.com/loikx/tests-labwork5/internal/application/port"
	"github.com/loikx/tests-labwork5/internal/domain/repository"
	"github.com/loikx/tests-labwork5/internal/domain/service"
)

type ApplyPromoCode interface {
	Apply(ctx context.Context, code, userID, orderID string) (ApplyResult, error)
}

type applyPromoCode struct{}

func NewApplyPromoCode(
	promos repository.PromoCodeRepository,
	pricing port.PricingService,
	clock port.Clock,
	transaction port.UsageTransaction,
	rules service.ApplicationRule,
	calculator service.DiscountCalculator,
) ApplyPromoCode {
	return &applyPromoCode{}
}

func (a *applyPromoCode) Apply(ctx context.Context, code, userID, orderID string) (ApplyResult, error) {
	return nil, errors.New("promo code application is not implemented")
}

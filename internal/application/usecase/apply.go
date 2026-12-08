package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/loikx/tests-labwork5/internal/application/port"
	"github.com/loikx/tests-labwork5/internal/domain/model"
	"github.com/loikx/tests-labwork5/internal/domain/repository"
	"github.com/loikx/tests-labwork5/internal/domain/service"
)

type ApplyPromoCode interface {
	Apply(ctx context.Context, code, userID, orderID string) (ApplyResult, error)
}

func NewApplyPromoCode(promos repository.PromoCodeRepository, usages port.UsageTransaction, pricing port.PricingService, clock port.Clock) ApplyPromoCode {
	return applyPromoCode{
		promos: promos, usages: usages, pricing: pricing, clock: clock,
		rule: service.NewApplicationRule(), calculator: service.NewDiscountCalculator(),
	}
}

type applyPromoCode struct {
	promos     repository.PromoCodeRepository
	usages     port.UsageTransaction
	pricing    port.PricingService
	clock      port.Clock
	rule       service.ApplicationRule
	calculator service.DiscountCalculator
}

func (a applyPromoCode) Apply(ctx context.Context, code, userID, orderID string) (ApplyResult, error) {
	promo, err := a.promos.FindByCode(ctx, code)
	if errors.Is(err, repository.ErrPromoCodeNotFound) {
		return nil, model.PromoNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find promo code: %w", err)
	}
	order, err := a.pricing.GetOrderPricing(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", model.PricingUnavailable, err)
	}
	if order == nil {
		return nil, model.PricingUnavailable
	}

	var result ApplyResult
	err = a.usages.Do(ctx, code, func(ctx context.Context, reader repository.UsageReader, recorder repository.UsageRecorder) error {
		usage, err := reader.GetUsage(ctx, code, userID)
		if err != nil {
			return err
		}
		if err := a.rule.Validate(promo, order, usage, a.clock.Now()); err != nil {
			return err
		}
		calculation, err := a.calculator.Calculate(order.CurrentPrice(), promo.Discount())
		if err != nil {
			return err
		}
		if err := recorder.RecordSuccess(ctx, code, userID, orderID); err != nil {
			return err
		}
		result = calculation
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

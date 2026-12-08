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

type applyPromoCode struct {
	promos      repository.PromoCodeRepository
	pricing     port.PricingService
	clock       port.Clock
	transaction port.UsageTransaction
	rules       service.ApplicationRule
	calculator  service.DiscountCalculator
}

func NewApplyPromoCode(
	promos repository.PromoCodeRepository,
	pricing port.PricingService,
	clock port.Clock,
	transaction port.UsageTransaction,
	rules service.ApplicationRule,
	calculator service.DiscountCalculator,
) ApplyPromoCode {
	return &applyPromoCode{
		promos:      promos,
		pricing:     pricing,
		clock:       clock,
		transaction: transaction,
		rules:       rules,
		calculator:  calculator,
	}
}

func (a *applyPromoCode) Apply(ctx context.Context, code, userID, orderID string) (ApplyResult, error) {
	promo, err := a.promos.FindByCode(ctx, code)
	if errors.Is(err, repository.ErrPromoCodeNotFound) {
		return nil, model.NewRejection(model.RejectionPromoCodeNotFound, "promo code not found")
	}
	if err != nil {
		return nil, fmt.Errorf("find promo code: %w", err)
	}

	order, err := a.pricing.GetOrderPricing(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("get order pricing: %w", err)
	}

	promoCode := promo.Code()
	var result ApplyResult
	err = a.transaction.Do(ctx, promoCode, func(ctx context.Context, reader repository.UsageReader, recorder repository.UsageRecorder) error {
		usage, err := reader.GetUsage(ctx, promoCode, userID)
		if err != nil {
			return fmt.Errorf("get promo code usage: %w", err)
		}
		if err := a.rules.Validate(promo, order, usage, a.clock.Now()); err != nil {
			return err
		}
		calculation, err := a.calculator.Calculate(order.CurrentPrice(), promo.Discount())
		if err != nil {
			return fmt.Errorf("calculate discount: %w", err)
		}
		if err := recorder.RecordSuccess(ctx, promoCode, userID, orderID); err != nil {
			return fmt.Errorf("record promo code usage: %w", err)
		}

		result = calculation
		return nil
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

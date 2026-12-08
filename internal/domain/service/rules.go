package service

import (
	"time"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

type ApplicationRule interface {
	Validate(promo model.PromoCode, order model.Order, usage model.Usage, now time.Time) error
}

type applicationRules struct{}

func NewApplicationRules() ApplicationRule {
	return &applicationRules{}
}

func (r *applicationRules) Validate(promo model.PromoCode, order model.Order, usage model.Usage, now time.Time) error {
	if now.Before(promo.ValidFrom()) || now.After(promo.ValidUntil()) {
		return model.NewRejection(model.RejectionPromoCodeInactive, "promo code is outside its validity period")
	}
	if order.CurrentPrice() < promo.MinimumOrderPrice() {
		return model.NewRejection(model.RejectionMinimumOrderPrice, "order price is below the promo code minimum")
	}
	if limit, limited := promo.UsageLimit(); limited && usage.TotalUses() >= limit {
		return model.NewRejection(model.RejectionUsageLimitReached, "promo code usage limit reached")
	}
	if promo.OncePerUser() && usage.UsedByUser() {
		return model.NewRejection(model.RejectionAlreadyUsed, "user has already applied this promo code")
	}
	if order.HasAppliedDiscount() && !promo.CompatibleWithOtherDiscounts() {
		return model.NewRejection(model.RejectionIncompatibleDiscount, "promo code is incompatible with the existing discount")
	}

	return nil
}

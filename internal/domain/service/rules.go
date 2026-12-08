package service

import (
	"time"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

type ApplicationRule interface {
	Validate(promo model.PromoCode, order model.Order, usage model.Usage, now time.Time) error
}

type applicationRule struct{}

func NewApplicationRule() ApplicationRule {
	return applicationRule{}
}

func (applicationRule) Validate(promo model.PromoCode, order model.Order, usage model.Usage, now time.Time) error {
	if now.Before(promo.ValidFrom()) {
		return model.PromoNotStarted
	}
	if until := promo.ValidUntil(); !until.IsZero() && now.After(until) {
		return model.PromoExpired
	}
	if order.CurrentPrice() < promo.MinimumOrderPrice() {
		return model.MinimumPriceNotMet
	}
	if limit, limited := promo.UsageLimit(); limited && usage.TotalUses() >= limit {
		return model.UsageLimitReached
	}
	if promo.OncePerUser() && usage.UsedByUser() {
		return model.AlreadyUsedByUser
	}
	if !promo.CompatibleWithOtherDiscounts() && order.HasAppliedDiscount() {
		return model.IncompatibleDiscount
	}
	return nil
}

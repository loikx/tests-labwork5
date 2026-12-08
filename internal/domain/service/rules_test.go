package service_test

import (
	"errors"
	"testing"
	"time"

	"github.com/loikx/tests-labwork5/internal/domain/model"
	"github.com/loikx/tests-labwork5/internal/domain/service"
)

func TestApplicationRules_Validate(t *testing.T) {
	start := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC)
	active := start.Add(24 * time.Hour)
	promo := rulePromoCode{start: start, end: end, minimum: 100_000}
	order := ruleOrder{price: 105_000}

	tests := []struct {
		name     string
		promo    rulePromoCode
		order    ruleOrder
		usage    ruleUsage
		now      time.Time
		wantCode string
	}{
		{
			name: "valid_at_start", promo: promo, order: order, now: start,
		},
		{
			name: "valid_at_end", promo: promo, order: order, now: end,
		},
		{
			name: "before_validity_period", promo: promo, order: order, now: start.Add(-time.Nanosecond),
			wantCode: model.RejectionPromoCodeInactive,
		},
		{
			name: "expired", promo: promo, order: order, now: end.Add(time.Nanosecond),
			wantCode: model.RejectionPromoCodeInactive,
		},
		{
			name: "below_minimum", promo: promo, order: ruleOrder{price: 99_999}, now: active,
			wantCode: model.RejectionMinimumOrderPrice,
		},
		{
			name: "at_minimum", promo: promo, order: ruleOrder{price: 100_000}, now: active,
		},
		{
			name: "unlimited_after_many_uses", promo: promo, order: order, usage: ruleUsage{total: 1000}, now: active,
		},
		{
			name: "limit_has_one_use_left", promo: rulePromoCode{start: start, end: end, limit: 2, limited: true},
			order: order, usage: ruleUsage{total: 1}, now: active,
		},
		{
			name: "usage_limit_reached", promo: rulePromoCode{start: start, end: end, limit: 2, limited: true},
			order: order, usage: ruleUsage{total: 2}, now: active,
			wantCode: model.RejectionUsageLimitReached,
		},
		{
			name: "zero_usage_limit", promo: rulePromoCode{start: start, end: end, limited: true},
			order: order, now: active, wantCode: model.RejectionUsageLimitReached,
		},
		{
			name: "already_used_by_user", promo: rulePromoCode{start: start, end: end, oncePerUser: true},
			order: order, usage: ruleUsage{total: 1, usedByUser: true}, now: active,
			wantCode: model.RejectionAlreadyUsed,
		},
		{
			name: "used_only_by_another_user", promo: rulePromoCode{start: start, end: end, oncePerUser: true},
			order: order, usage: ruleUsage{total: 1}, now: active,
		},
		{
			name: "repeat_use_allowed", promo: promo, order: order,
			usage: ruleUsage{total: 1, usedByUser: true}, now: active,
		},
		{
			name: "incompatible_with_existing_discount", promo: promo,
			order: ruleOrder{price: 105_000, hasDiscount: true}, now: active,
			wantCode: model.RejectionIncompatibleDiscount,
		},
		{
			name: "compatible_with_existing_discount", promo: rulePromoCode{start: start, end: end, compatible: true},
			order: ruleOrder{price: 105_000, hasDiscount: true}, now: active,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rules := service.NewApplicationRules()
			err := rules.Validate(tt.promo, tt.order, tt.usage, tt.now)
			if tt.wantCode == "" {
				if err != nil {
					t.Fatalf("Validate() returned an unexpected error: %v", err)
				}
				return
			}

			var rejection model.Rejection
			if !errors.As(err, &rejection) {
				t.Fatalf("Validate() error = %v, want rejection %s", err, tt.wantCode)
			}
			if rejection.Code() != tt.wantCode {
				t.Errorf("rejection code = %q, want %q", rejection.Code(), tt.wantCode)
			}
		})
	}
}

type rulePromoCode struct {
	start       time.Time
	end         time.Time
	minimum     int64
	limit       int64
	limited     bool
	oncePerUser bool
	compatible  bool
}

func (p rulePromoCode) Code() string { return "TEST" }

func (p rulePromoCode) Discount() model.Discount {
	return calculatorDiscountFixture{kind: "PERCENT", value: 20}
}

func (p rulePromoCode) ValidFrom() time.Time { return p.start }

func (p rulePromoCode) ValidUntil() time.Time { return p.end }

func (p rulePromoCode) MinimumOrderPrice() int64 { return p.minimum }

func (p rulePromoCode) UsageLimit() (int64, bool) { return p.limit, p.limited }

func (p rulePromoCode) OncePerUser() bool { return p.oncePerUser }

func (p rulePromoCode) CompatibleWithOtherDiscounts() bool { return p.compatible }

type ruleOrder struct {
	price       int64
	hasDiscount bool
}

func (o ruleOrder) ID() string { return "order-1" }

func (o ruleOrder) CurrentPrice() int64 { return o.price }

func (o ruleOrder) HasAppliedDiscount() bool { return o.hasDiscount }

type ruleUsage struct {
	total      int64
	usedByUser bool
}

func (u ruleUsage) TotalUses() int64 { return u.total }

func (u ruleUsage) UsedByUser() bool { return u.usedByUser }

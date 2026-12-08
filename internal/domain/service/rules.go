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
	return nil
}

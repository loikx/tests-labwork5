package service

import "github.com/loikx/tests-labwork5/internal/domain/model"

type DiscountCalculator interface {
	Calculate(currentPrice int64, discount model.Discount) (model.DiscountCalculation, error)
}

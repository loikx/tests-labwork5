package service

import (
	"errors"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

type DiscountCalculator interface {
	Calculate(currentPrice int64, discount model.Discount) (model.DiscountCalculation, error)
}

type discountCalculator struct{}

func NewDiscountCalculator() DiscountCalculator {
	return &discountCalculator{}
}

func (c *discountCalculator) Calculate(currentPrice int64, discount model.Discount) (model.DiscountCalculation, error) {
	var discountAmount int64

	switch discount.Type() {
	case "PERCENT":
		discountAmount = currentPrice * discount.Value() / 100
	case "FIXED":
		discountAmount = discount.Value()
	default:
		return nil, errors.New("unsupported discount type")
	}

	if discountAmount > currentPrice {
		discountAmount = currentPrice
	}

	return model.NewDiscountCalculation(currentPrice, discountAmount), nil
}

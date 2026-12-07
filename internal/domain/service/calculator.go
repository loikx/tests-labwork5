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
	if currentPrice < 0 {
		return nil, errors.New("current price must not be negative")
	}
	if discount == nil {
		return nil, errors.New("discount is required")
	}

	value := discount.Value()
	if value < 0 {
		return nil, errors.New("discount value must not be negative")
	}

	var discountAmount int64

	switch discount.Type() {
	case "PERCENT":
		if value >= 100 {
			discountAmount = currentPrice
		} else {
			// Считаем целую часть и остаток отдельно, чтобы избежать переполнения.
			discountAmount = (currentPrice/100)*value + (currentPrice%100)*value/100
		}
	case "FIXED":
		discountAmount = value
	default:
		return nil, errors.New("unsupported discount type")
	}

	if discountAmount > currentPrice {
		discountAmount = currentPrice
	}

	return model.NewDiscountCalculation(currentPrice, discountAmount), nil
}

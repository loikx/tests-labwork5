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
	return nil, errors.New("discount calculator is not implemented")
}

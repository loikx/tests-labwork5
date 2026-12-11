package model

type DiscountCalculation interface {
	OriginalPrice() int64
	DiscountAmount() int64
	FinalPrice() int64
}

type discountCalculation struct {
	originalPrice  int64
	discountAmount int64
}

func NewDiscountCalculation(originalPrice, discountAmount int64) DiscountCalculation {
	return discountCalculation{
		originalPrice:  originalPrice,
		discountAmount: discountAmount,
	}
}

func (c discountCalculation) OriginalPrice() int64 {
	return c.originalPrice
}

func (c discountCalculation) DiscountAmount() int64 {
	return c.discountAmount
}

func (c discountCalculation) FinalPrice() int64 {
	return c.originalPrice - c.discountAmount
}

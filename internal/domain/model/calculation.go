package model

type DiscountCalculation interface {
	OriginalPrice() int64
	DiscountAmount() int64
	FinalPrice() int64
}

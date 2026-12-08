package usecase

type ApplyResult interface {
	OriginalPrice() int64
	DiscountAmount() int64
	FinalPrice() int64
}

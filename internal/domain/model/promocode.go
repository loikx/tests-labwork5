package model

import "time"

type Discount interface {
	Type() string
	Value() int64
}

type PromoCode interface {
	Code() string
	Discount() Discount
	ValidFrom() time.Time
	ValidUntil() time.Time
	MinimumOrderPrice() int64
	UsageLimit() (limit int64, limited bool)
	OncePerUser() bool
	CompatibleWithOtherDiscounts() bool
}

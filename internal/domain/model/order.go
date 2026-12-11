package model

type Order interface {
	ID() string
	CurrentPrice() int64
	HasAppliedDiscount() bool
}

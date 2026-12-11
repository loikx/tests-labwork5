package model

type Usage interface {
	TotalUses() int64
	UsedByUser() bool
}

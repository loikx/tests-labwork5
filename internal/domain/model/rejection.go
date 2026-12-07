package model

type Rejection interface {
	error
	Code() string
}

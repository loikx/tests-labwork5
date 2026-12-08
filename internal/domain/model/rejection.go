package model

const (
	RejectionPromoCodeNotFound    = "PROMOCODE_NOT_FOUND"
	RejectionPromoCodeInactive    = "PROMOCODE_INACTIVE"
	RejectionMinimumOrderPrice    = "MINIMUM_ORDER_PRICE"
	RejectionUsageLimitReached    = "USAGE_LIMIT_REACHED"
	RejectionAlreadyUsed          = "ALREADY_USED"
	RejectionIncompatibleDiscount = "INCOMPATIBLE_DISCOUNT"
)

type Rejection interface {
	error
	Code() string
}

type rejection struct {
	code    string
	message string
}

func NewRejection(code, message string) Rejection {
	return rejection{code: code, message: message}
}

func (r rejection) Error() string { return r.message }

func (r rejection) Code() string { return r.code }

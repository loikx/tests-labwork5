package model

type Rejection interface {
	error
	Code() string
}

type RejectionReason string

const (
	PromoNotFound        RejectionReason = "promocode_not_found"
	PricingUnavailable   RejectionReason = "pricing_unavailable"
	PromoNotStarted      RejectionReason = "promocode_not_started"
	PromoExpired         RejectionReason = "promocode_expired"
	MinimumPriceNotMet   RejectionReason = "minimum_price_not_met"
	UsageLimitReached    RejectionReason = "usage_limit_reached"
	AlreadyUsedByUser    RejectionReason = "already_used_by_user"
	IncompatibleDiscount RejectionReason = "incompatible_discount"
)

func (r RejectionReason) Error() string { return string(r) }
func (r RejectionReason) Code() string  { return string(r) }

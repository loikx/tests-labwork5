package usecase

import "context"

type ApplyPromoCode interface {
	Apply(ctx context.Context, code, userID, orderID string) (ApplyResult, error)
}

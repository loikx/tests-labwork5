package port

import (
	"context"
	"errors"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

var (
	ErrOrderNotFound      = errors.New("order not found")
	ErrPricingUnavailable = errors.New("pricing service unavailable")
)

type PricingService interface {
	// GetOrderPricing returns ErrOrderNotFound for a missing order and
	// ErrPricingUnavailable if pricing data cannot be obtained from the service.
	GetOrderPricing(ctx context.Context, orderID string) (model.Order, error)
}

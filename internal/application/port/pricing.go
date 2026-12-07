package port

import (
	"context"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

type PricingService interface {
	GetOrderPricing(ctx context.Context, orderID string) (model.Order, error)
}

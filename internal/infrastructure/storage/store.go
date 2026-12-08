package storage

import (
	"context"
	"errors"
	"time"

	"github.com/loikx/tests-labwork5/internal/application/port"
	"github.com/loikx/tests-labwork5/internal/domain/model"
)

type Promo struct {
	Code                string
	DiscountType        string
	DiscountValue       int64
	ValidFrom           time.Time
	ValidUntil          time.Time
	MinimumOrderPrice   int64
	UsageLimit          *int64
	OncePerUser         bool
	AllowOtherDiscounts bool
}

type Store struct{}

var errNotImplemented = errors.New("storage is not implemented")

func Open(path string, initial ...Promo) (*Store, error) {
	return nil, errNotImplemented
}

func (s *Store) FindByCode(ctx context.Context, code string) (model.PromoCode, error) {
	return nil, errNotImplemented
}

func (s *Store) GetUsage(ctx context.Context, code, userID string) (model.Usage, error) {
	return nil, errNotImplemented
}

func (s *Store) Do(ctx context.Context, code string, operation port.Operation) error {
	return errNotImplemented
}

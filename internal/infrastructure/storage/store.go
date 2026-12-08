package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/loikx/tests-labwork5/internal/application/port"
	"github.com/loikx/tests-labwork5/internal/domain/model"
	"github.com/loikx/tests-labwork5/internal/domain/repository"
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

type Store struct {
	mu    sync.Mutex
	path  string
	state snapshot
}

type snapshot struct {
	Promos map[string]Promo
	Uses   []usageRecord
}

type usageRecord struct {
	Code    string
	UserID  string
	OrderID string
}

// Open loads the saved state or seeds a new file.
// Use one Store per file for writes.
func Open(path string, initial ...Promo) (*Store, error) {
	store := &Store{path: path}
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(data, &store.state); err != nil {
			return nil, fmt.Errorf("decode promo store: %w", err)
		}
	case errors.Is(err, os.ErrNotExist):
		store.state.Promos = make(map[string]Promo, len(initial))
		for _, promo := range initial {
			if promo.Code == "" {
				return nil, errors.New("promo code is required")
			}
			if _, exists := store.state.Promos[promo.Code]; exists {
				return nil, fmt.Errorf("duplicate promo code %q", promo.Code)
			}
			if promo.UsageLimit != nil {
				limit := *promo.UsageLimit
				promo.UsageLimit = &limit
			}
			store.state.Promos[promo.Code] = promo
		}
		if err := save(path, store.state); err != nil {
			return nil, fmt.Errorf("create promo store: %w", err)
		}
	default:
		return nil, fmt.Errorf("read promo store: %w", err)
	}
	return store, nil
}

func (s *Store) FindByCode(ctx context.Context, code string) (model.PromoCode, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	promo, exists := s.state.Promos[code]
	if !exists {
		return nil, repository.ErrPromoCodeNotFound
	}
	return storedPromo{promo}, nil
}

func (s *Store) GetUsage(ctx context.Context, code, userID string) (model.Usage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return summarize(s.state.Uses, code, userID), nil
}

func (s *Store) Do(ctx context.Context, code string, operation port.Operation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, exists := s.state.Promos[code]; !exists {
		return repository.ErrPromoCodeNotFound
	}

	tx := &usageTransaction{code: code, saved: s.state.Uses}
	if err := operation(ctx, tx, tx); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(tx.pending) == 0 {
		return nil
	}
	next := snapshot{Promos: s.state.Promos, Uses: slices.Concat(s.state.Uses, tx.pending)}
	if err := save(s.path, next); err != nil {
		return fmt.Errorf("save promo usage: %w", err)
	}
	s.state.Uses = next.Uses
	return nil
}

type usageTransaction struct {
	code    string
	saved   []usageRecord
	pending []usageRecord
}

func (tx *usageTransaction) GetUsage(ctx context.Context, code, userID string) (model.Usage, error) {
	if err := tx.check(ctx, code); err != nil {
		return nil, err
	}
	saved := summarize(tx.saved, code, userID)
	pending := summarize(tx.pending, code, userID)
	return usage{total: saved.total + pending.total, usedByUser: saved.usedByUser || pending.usedByUser}, nil
}

func (tx *usageTransaction) RecordSuccess(ctx context.Context, code, userID, orderID string) error {
	if err := tx.check(ctx, code); err != nil {
		return err
	}
	tx.pending = append(tx.pending, usageRecord{Code: code, UserID: userID, OrderID: orderID})
	return nil
}

func (tx *usageTransaction) check(ctx context.Context, code string) error {
	if code != tx.code {
		return fmt.Errorf("promo code %q is outside the transaction for %q", code, tx.code)
	}
	return ctx.Err()
}

func save(path string, state snapshot) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".promocodes-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	writeErr := json.NewEncoder(file).Encode(state)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

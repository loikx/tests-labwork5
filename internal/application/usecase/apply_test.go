package usecase_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/loikx/tests-labwork5/internal/application/port"
	"github.com/loikx/tests-labwork5/internal/application/usecase"
	"github.com/loikx/tests-labwork5/internal/domain/model"
	"github.com/loikx/tests-labwork5/internal/domain/repository"
	"github.com/loikx/tests-labwork5/internal/domain/service"
)

func TestApplyPromoCode_RecordsSuccessfulApplication(t *testing.T) {
	deps := &applyDependencies{}
	apply := usecase.NewApplyPromoCode(deps, deps, deps, deps,
		service.NewApplicationRules(), service.NewDiscountCalculator())

	result, err := apply.Apply(context.Background(), "TEST", "user-1", "order-1")
	if err != nil {
		t.Fatalf("Apply() returned an unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("Apply() returned a nil result")
	}
	if result.OriginalPrice() != 200_000 || result.DiscountAmount() != 40_000 || result.FinalPrice() != 160_000 {
		t.Errorf("Apply() prices = (%d, %d, %d), want (200000, 40000, 160000)",
			result.OriginalPrice(), result.DiscountAmount(), result.FinalPrice())
	}
	wantCalls := []string{"find:TEST", "pricing:order-1", "transaction:TEST", "usage:TEST:user-1", "record:TEST:user-1:order-1"}
	if !reflect.DeepEqual(deps.calls, wantCalls) {
		t.Errorf("calls = %v, want %v", deps.calls, wantCalls)
	}
	if deps.records != 1 {
		t.Errorf("committed uses = %d, want 1", deps.records)
	}
}

func TestApplyPromoCode_RejectionAndFailureDoNotRecordUsage(t *testing.T) {
	readError := errors.New("usage lookup failed")
	writeError := errors.New("usage write failed")
	commitError := errors.New("usage commit failed")
	repositoryError := errors.New("promo lookup failed")

	tests := []struct {
		name     string
		deps     applyDependencies
		wantCode string
		wantErr  error
		wantCall string
	}{
		{
			name: "missing_promo", deps: applyDependencies{promoErr: repository.ErrPromoCodeNotFound},
			wantCode: model.RejectionPromoCodeNotFound, wantCall: "find:TEST",
		},
		{
			name: "promo_lookup_failure", deps: applyDependencies{promoErr: repositoryError},
			wantErr: repositoryError, wantCall: "find:TEST",
		},
		{
			name: "pricing_service_unavailable", deps: applyDependencies{pricingErr: port.ErrPricingUnavailable},
			wantErr: port.ErrPricingUnavailable, wantCall: "pricing:order-1",
		},
		{
			name: "order_not_found", deps: applyDependencies{pricingErr: port.ErrOrderNotFound},
			wantErr: port.ErrOrderNotFound, wantCall: "pricing:order-1",
		},
		{
			name: "usage_lookup_failure", deps: applyDependencies{usageErr: readError},
			wantErr: readError, wantCall: "usage:TEST:user-1",
		},
		{
			name: "limit_reached", deps: applyDependencies{totalUses: 1},
			wantCode: model.RejectionUsageLimitReached, wantCall: "usage:TEST:user-1",
		},
		{
			name: "incompatible_discount", deps: applyDependencies{hasDiscount: true},
			wantCode: model.RejectionIncompatibleDiscount, wantCall: "usage:TEST:user-1",
		},
		{
			name: "calculation_failure", deps: applyDependencies{discountValue: -1},
			wantCall: "usage:TEST:user-1",
		},
		{
			name: "record_failure", deps: applyDependencies{recordErr: writeError},
			wantErr: writeError, wantCall: "record:TEST:user-1:order-1",
		},
		{
			name: "commit_failure", deps: applyDependencies{commitErr: commitError},
			wantErr: commitError, wantCall: "record:TEST:user-1:order-1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deps := tt.deps
			apply := usecase.NewApplyPromoCode(&deps, &deps, &deps, &deps,
				service.NewApplicationRules(), service.NewDiscountCalculator())
			result, err := apply.Apply(context.Background(), "TEST", "user-1", "order-1")
			if err == nil || result != nil {
				t.Fatalf("Apply() = (%v, %v), want a nil result and an error", result, err)
			}
			if tt.wantCode != "" {
				var rejection model.Rejection
				if !errors.As(err, &rejection) || rejection.Code() != tt.wantCode {
					t.Errorf("Apply() error = %v, want rejection %s", err, tt.wantCode)
				}
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("Apply() error = %v, want %v", err, tt.wantErr)
			}
			if len(deps.calls) == 0 || deps.calls[len(deps.calls)-1] != tt.wantCall {
				t.Errorf("calls = %v, want last call %q", deps.calls, tt.wantCall)
			}
			if deps.records != 0 {
				t.Errorf("committed uses = %d, want 0", deps.records)
			}
		})
	}
}

func TestApplyPromoCode_PricingFailureCanBeRetried(t *testing.T) {
	deps := &applyDependencies{pricingErr: port.ErrPricingUnavailable}
	apply := usecase.NewApplyPromoCode(deps, deps, deps, deps,
		service.NewApplicationRules(), service.NewDiscountCalculator())

	_, err := apply.Apply(context.Background(), "TEST", "user-1", "order-1")
	if !errors.Is(err, port.ErrPricingUnavailable) || deps.records != 0 {
		t.Fatalf("first Apply() error = %v, committed uses = %d, want pricing error and zero uses", err, deps.records)
	}

	deps.pricingErr = nil
	result, err := apply.Apply(context.Background(), "TEST", "user-1", "order-1")
	if err != nil || result == nil || deps.records != 1 {
		t.Fatalf("retry Apply() = (%v, %v), committed uses = %d, want success and one use", result, err, deps.records)
	}
}

type applyDependencies struct {
	promoErr      error
	pricingErr    error
	usageErr      error
	recordErr     error
	commitErr     error
	totalUses     int64
	hasDiscount   bool
	discountValue int64
	calls         []string
	records       int64
}

func (d *applyDependencies) Now() time.Time {
	return time.Date(2026, time.June, 15, 12, 0, 0, 0, time.UTC)
}

func (d *applyDependencies) FindByCode(_ context.Context, code string) (model.PromoCode, error) {
	d.calls = append(d.calls, "find:"+code)
	if d.promoErr != nil {
		return nil, d.promoErr
	}
	value := d.discountValue
	if value == 0 {
		value = 20
	}
	return applyPromo{code: code, value: value}, nil
}

func (d *applyDependencies) GetOrderPricing(_ context.Context, orderID string) (model.Order, error) {
	d.calls = append(d.calls, "pricing:"+orderID)
	if d.pricingErr != nil {
		return nil, d.pricingErr
	}
	return applyOrder{id: orderID, hasDiscount: d.hasDiscount}, nil
}

func (d *applyDependencies) Do(ctx context.Context, code string, operation port.Operation) error {
	d.calls = append(d.calls, "transaction:"+code)
	tx := &applyUsageTransaction{deps: d}
	if err := operation(ctx, tx, tx); err != nil {
		return err
	}
	if d.commitErr != nil {
		return d.commitErr
	}
	d.records += tx.pendingUses
	return nil
}

type applyUsageTransaction struct {
	deps        *applyDependencies
	pendingUses int64
}

func (tx *applyUsageTransaction) GetUsage(_ context.Context, code, userID string) (model.Usage, error) {
	d := tx.deps
	d.calls = append(d.calls, "usage:"+code+":"+userID)
	if d.usageErr != nil {
		return nil, d.usageErr
	}
	return applyUsage(d.totalUses + d.records), nil
}

func (tx *applyUsageTransaction) RecordSuccess(_ context.Context, code, userID, orderID string) error {
	d := tx.deps
	d.calls = append(d.calls, "record:"+code+":"+userID+":"+orderID)
	if d.recordErr != nil {
		return d.recordErr
	}
	tx.pendingUses++
	return nil
}

type applyPromo struct {
	code  string
	value int64
}

func (p applyPromo) Code() string { return p.code }

func (p applyPromo) Discount() model.Discount { return applyDiscount(p.value) }

func (p applyPromo) ValidFrom() time.Time {
	return time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
}

func (p applyPromo) ValidUntil() time.Time {
	return time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC)
}

func (p applyPromo) MinimumOrderPrice() int64 { return 100_000 }

func (p applyPromo) UsageLimit() (int64, bool) { return 1, true }

func (p applyPromo) OncePerUser() bool { return false }

func (p applyPromo) CompatibleWithOtherDiscounts() bool { return false }

type applyDiscount int64

func (d applyDiscount) Type() string { return "PERCENT" }

func (d applyDiscount) Value() int64 { return int64(d) }

type applyOrder struct {
	id          string
	hasDiscount bool
}

func (o applyOrder) ID() string { return o.id }

func (o applyOrder) CurrentPrice() int64 { return 200_000 }

func (o applyOrder) HasAppliedDiscount() bool { return o.hasDiscount }

type applyUsage int64

func (u applyUsage) TotalUses() int64 { return int64(u) }

func (u applyUsage) UsedByUser() bool { return false }

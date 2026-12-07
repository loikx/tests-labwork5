package service_test

import (
	"testing"

	"github.com/loikx/tests-labwork5/internal/domain/service"
)

func TestDiscountCalculator_Fixed(t *testing.T) {
	tests := []struct {
		name           string
		currentPrice   int64
		fixedAmount    int64
		wantDiscount   int64
		wantFinalPrice int64
		wantError      bool
	}{
		{
			name:           "subtracts_fixed_amount_from_current_price",
			currentPrice:   100_000,
			fixedAmount:    10_000,
			wantDiscount:   10_000,
			wantFinalPrice: 90_000,
		},
		{
			name:           "discount_equal_to_price_makes_order_free",
			currentPrice:   200_000,
			fixedAmount:    200_000,
			wantDiscount:   200_000,
			wantFinalPrice: 0,
		},
		{
			name:           "discount_above_price_is_capped_at_price",
			currentPrice:   200_000,
			fixedAmount:    300_000,
			wantDiscount:   200_000,
			wantFinalPrice: 0,
		},
		{
			name:           "zero_current_price",
			currentPrice:   0,
			fixedAmount:    10_000,
			wantDiscount:   0,
			wantFinalPrice: 0,
		},
		{
			name:         "negative_price_with_fixed_discount",
			currentPrice: -100,
			fixedAmount:  1_000,
			wantError:    true,
		},
		{
			name:         "negative_fixed_amount",
			currentPrice: 10_000,
			fixedAmount:  -1_000,
			wantError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calculator := service.NewDiscountCalculator()
			discount := calculatorDiscountFixture{kind: "FIXED", value: tt.fixedAmount}

			result, err := calculator.Calculate(tt.currentPrice, discount)
			if tt.wantError {
				if err == nil {
					t.Fatal("Calculate() accepted negative input, want an error")
				}
				if result != nil {
					t.Error("Calculate() returned a calculation for negative input, want nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Calculate() returned an unexpected error: %v", err)
			}

			assertCalculatorResult(t, result, tt.currentPrice, tt.wantDiscount, tt.wantFinalPrice)
		})
	}
}

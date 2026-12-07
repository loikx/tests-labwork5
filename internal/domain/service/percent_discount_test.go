package service_test

import (
	"testing"

	"github.com/loikx/tests-labwork5/internal/domain/model"
	"github.com/loikx/tests-labwork5/internal/domain/service"
)

func TestDiscountCalculator_Percent(t *testing.T) {
	tests := []struct {
		name           string
		currentPrice   int64
		percent        int64
		wantDiscount   int64
		wantFinalPrice int64
		wantError      bool
	}{
		{
			name:           "thirty_percent_of_current_price",
			currentPrice:   10_000,
			percent:        30,
			wantDiscount:   3_000,
			wantFinalPrice: 7_000,
		},
		{
			name:           "twenty_percent_preserves_kopecks",
			currentPrice:   12_345,
			percent:        20,
			wantDiscount:   2_469,
			wantFinalPrice: 9_876,
		},
		{
			name:           "hundred_percent_makes_order_free",
			currentPrice:   200_000,
			percent:        100,
			wantDiscount:   200_000,
			wantFinalPrice: 0,
		},
		{
			name:           "zero_current_price",
			currentPrice:   0,
			percent:        30,
			wantDiscount:   0,
			wantFinalPrice: 0,
		},
		{
			name:         "negative_price_with_percent_discount",
			currentPrice: -100,
			percent:      30,
			wantError:    true,
		},
		{
			name:         "negative_percent",
			currentPrice: 10_000,
			percent:      -10,
			wantError:    true,
		},
		{
			name:           "thirty_percent_without_intermediate_overflow",
			currentPrice:   9_000_000_000_000_000_000,
			percent:        30,
			wantDiscount:   2_700_000_000_000_000_000,
			wantFinalPrice: 6_300_000_000_000_000_000,
		},
		{
			name:           "hundred_percent_without_intermediate_overflow",
			currentPrice:   9_000_000_000_000_000_000,
			percent:        100,
			wantDiscount:   9_000_000_000_000_000_000,
			wantFinalPrice: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calculator := service.NewDiscountCalculator()
			discount := calculatorDiscountFixture{kind: "PERCENT", value: tt.percent}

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

func TestDiscountCalculator_RejectsNilDiscount(t *testing.T) {
	var nilDiscount *calculatorDiscountFixture
	tests := []struct {
		name     string
		discount model.Discount
	}{
		{name: "nil_interface", discount: nil},
		{name: "typed_nil_pointer", discount: nilDiscount},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calculator := service.NewDiscountCalculator()
			defer func() {
				if value := recover(); value != nil {
					t.Fatalf("Calculate() panicked for a nil discount: %v; want an error", value)
				}
			}()

			result, err := calculator.Calculate(10_000, tt.discount)
			if err == nil {
				t.Fatal("Calculate() accepted a nil discount, want an error")
			}
			if result != nil {
				t.Error("Calculate() returned a calculation for a nil discount, want nil")
			}
		})
	}
}

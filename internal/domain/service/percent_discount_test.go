package service_test

import (
	"testing"

	"github.com/loikx/tests-labwork5/internal/domain/service"
)

func TestDiscountCalculator_Percent(t *testing.T) {
	tests := []struct {
		name           string
		currentPrice   int64
		percent        int64
		wantDiscount   int64
		wantFinalPrice int64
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calculator := service.NewDiscountCalculator()
			discount := calculatorDiscountFixture{kind: "PERCENT", value: tt.percent}

			result, err := calculator.Calculate(tt.currentPrice, discount)
			if err != nil {
				t.Fatalf("Calculate() returned an unexpected error: %v", err)
			}

			assertCalculatorResult(t, result, tt.currentPrice, tt.wantDiscount, tt.wantFinalPrice)
		})
	}
}

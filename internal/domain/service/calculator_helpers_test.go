package service_test

import (
	"testing"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

type calculatorDiscountFixture struct {
	kind  string
	value int64
}

func (d calculatorDiscountFixture) Type() string {
	return d.kind
}

func (d calculatorDiscountFixture) Value() int64 {
	return d.value
}

func assertCalculatorResult(t *testing.T, result model.DiscountCalculation, wantOriginal, wantDiscount, wantFinal int64) {
	t.Helper()

	if result == nil {
		t.Fatal("Calculate() returned a nil result without an error")
	}
	if got := result.OriginalPrice(); got != wantOriginal {
		t.Errorf("OriginalPrice() = %d, want %d", got, wantOriginal)
	}
	if got := result.DiscountAmount(); got != wantDiscount {
		t.Errorf("DiscountAmount() = %d, want %d", got, wantDiscount)
	}
	if got := result.FinalPrice(); got != wantFinal {
		t.Errorf("FinalPrice() = %d, want %d", got, wantFinal)
	}
}

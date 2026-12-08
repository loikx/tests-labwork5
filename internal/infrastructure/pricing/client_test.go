package pricing_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/loikx/tests-labwork5/internal/application/port"
	"github.com/loikx/tests-labwork5/internal/infrastructure/pricing"
)

func TestGetOrderPricingContract(t *testing.T) {
	const orderID = "order/42 #"
	tests := []struct {
		name       string
		status     int
		body       string
		price      int64
		discounted bool
		wantError  bool
	}{
		{name: "discounted", status: http.StatusOK, body: `{"order_id":"order/42 #","current_price":9007199254740993,"has_applied_discount":true}`, price: 9007199254740993, discounted: true},
		{name: "zero without discount", status: http.StatusOK, body: `{"order_id":"order/42 #","current_price":0,"has_applied_discount":false,"currency":"RUB"}`},
		{name: "order not found", status: http.StatusNotFound, body: `{"reason":"order_not_found"}`, wantError: true},
		{name: "upstream unavailable", status: http.StatusServiceUnavailable, body: `{"reason":"unavailable"}`, wantError: true},
		{name: "unexpected success status", status: http.StatusCreated, body: `{"order_id":"order/42 #","current_price":100,"has_applied_discount":false}`, wantError: true},
		{name: "invalid JSON", status: http.StatusOK, body: `{"order_id":`, wantError: true},
		{name: "null response", status: http.StatusOK, body: `null`, wantError: true},
		{name: "trailing JSON", status: http.StatusOK, body: `{"order_id":"order/42 #","current_price":100,"has_applied_discount":false} {}`, wantError: true},
		{name: "missing order ID", status: http.StatusOK, body: `{"current_price":100,"has_applied_discount":false}`, wantError: true},
		{name: "wrong order", status: http.StatusOK, body: `{"order_id":"other","current_price":100,"has_applied_discount":false}`, wantError: true},
		{name: "negative price", status: http.StatusOK, body: `{"order_id":"order/42 #","current_price":-1,"has_applied_discount":false}`, wantError: true},
		{name: "missing price", status: http.StatusOK, body: `{"order_id":"order/42 #","has_applied_discount":false}`, wantError: true},
		{name: "null price", status: http.StatusOK, body: `{"order_id":"order/42 #","current_price":null,"has_applied_discount":false}`, wantError: true},
		{name: "price as string", status: http.StatusOK, body: `{"order_id":"order/42 #","current_price":"100","has_applied_discount":false}`, wantError: true},
		{name: "missing discount flag", status: http.StatusOK, body: `{"order_id":"order/42 #","current_price":100}`, wantError: true},
		{name: "null discount flag", status: http.StatusOK, body: `{"order_id":"order/42 #","current_price":100,"has_applied_discount":null}`, wantError: true},
		{name: "discount flag as string", status: http.StatusOK, body: `{"order_id":"order/42 #","current_price":100,"has_applied_discount":"false"}`, wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Method != http.MethodGet || r.URL.RequestURI() != "/orders/order%2F42%20%23/pricing" {
					t.Errorf("Pricing Service request = %s %s", r.Method, r.URL.RequestURI())
				}
				if body, err := io.ReadAll(r.Body); err != nil || len(body) != 0 {
					t.Errorf("Pricing Service request body = %q, err = %v", body, err)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			}))
			defer server.Close()

			var client port.PricingService = pricing.NewClient(server.URL+"/", server.Client())
			order, err := client.GetOrderPricing(t.Context(), orderID)
			if got := requests.Load(); got != 1 {
				t.Errorf("Pricing Service requests = %d, want 1", got)
			}
			if tt.wantError {
				if err == nil || order != nil {
					t.Fatalf("GetOrderPricing = (%v, %v), want no order and an error", order, err)
				}
				return
			}
			if err != nil || order == nil {
				t.Fatalf("GetOrderPricing = (%v, %v), want an order", order, err)
			}
			if order.ID() != orderID || order.CurrentPrice() != tt.price || order.HasAppliedDiscount() != tt.discounted {
				t.Errorf("order = (%q, %d, %t), want (%q, %d, %t)",
					order.ID(), order.CurrentPrice(), order.HasAppliedDiscount(), orderID, tt.price, tt.discounted)
			}
		})
	}
}

func TestGetOrderPricingEscapesDotSegments(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /orders/{id}/pricing", func(w http.ResponseWriter, r *http.Request) {
		if got := r.PathValue("id"); got != ".." {
			t.Errorf("order ID = %q, want %q", got, "..")
		}
		io.WriteString(w, `{"order_id":"..","current_price":100,"has_applied_discount":false}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	if _, err := pricing.NewClient(server.URL, server.Client()).GetOrderPricing(t.Context(), ".."); err != nil {
		t.Fatal(err)
	}
}

func TestGetOrderPricingPropagatesCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("canceled request reached Pricing Service")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	order, err := pricing.NewClient(server.URL, server.Client()).GetOrderPricing(ctx, "o1")
	if order != nil || !errors.Is(err, context.Canceled) {
		t.Errorf("GetOrderPricing = (%v, %v), want no order and context.Canceled", order, err)
	}
}

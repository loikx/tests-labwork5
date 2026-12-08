package httpapi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/loikx/tests-labwork5/internal/application/usecase"
	"github.com/loikx/tests-labwork5/internal/infrastructure/pricing"
	"github.com/loikx/tests-labwork5/internal/infrastructure/storage"
	"github.com/loikx/tests-labwork5/internal/transport/httpapi"
)

func TestApplyAPI(t *testing.T) {
	const request = `{"code":"SALE20","user_id":"u1","order_id":"o1"}`
	const order = `{"order_id":"o1","current_price":2000,"has_applied_discount":false}`
	const success = `{"original_price":2000,"discount_amount":400,"final_price":1600}`
	const badRequest = `{"reason":"invalid_request"}`

	type step struct {
		body          string
		pricingStatus int
		pricingBody   string
		wantStatus    int
		wantBody      string
		wantUses      int64
	}
	tests := []struct {
		name  string
		steps []step
	}{
		{"duplicate use", []step{
			{request, http.StatusOK, order, http.StatusOK, success, 1},
			{request, http.StatusOK, order, http.StatusConflict, `{"reason":"already_used_by_user"}`, 1},
		}},
		{"retry after pricing failure", []step{
			{request, http.StatusServiceUnavailable, `{"reason":"unavailable"}`, http.StatusServiceUnavailable, `{"reason":"pricing_unavailable"}`, 0},
			{request, http.StatusOK, order, http.StatusOK, success, 1},
		}},
		{"invalid pricing response", []step{
			{request, http.StatusOK, `{"order_id":"o1","current_price":2000}`, http.StatusServiceUnavailable, `{"reason":"pricing_unavailable"}`, 0},
		}},
		{"existing discount", []step{
			{request, http.StatusOK, `{"order_id":"o1","current_price":2000,"has_applied_discount":true}`, http.StatusConflict, `{"reason":"incompatible_discount"}`, 0},
		}},
		{"unknown code", []step{
			{`{"code":"OTHER","user_id":"u1","order_id":"o1"}`, 0, "", http.StatusNotFound, `{"reason":"promocode_not_found"}`, 0},
		}},
		{"malformed JSON", []step{
			{`{"code":`, 0, "", http.StatusBadRequest, badRequest, 0},
		}},
		{"multiple JSON values", []step{
			{request + " {}", 0, "", http.StatusBadRequest, badRequest, 0},
		}},
		{"missing code", []step{
			{`{"user_id":"u1","order_id":"o1"}`, 0, "", http.StatusBadRequest, badRequest, 0},
		}},
		{"blank user ID", []step{
			{`{"code":"SALE20","user_id":" ","order_id":"o1"}`, 0, "", http.StatusBadRequest, badRequest, 0},
		}},
		{"non-string order ID", []step{
			{`{"code":"SALE20","user_id":"u1","order_id":1}`, 0, "", http.StatusBadRequest, badRequest, 0},
		}},
		{"oversized body", []step{
			{request + strings.Repeat(" ", 4096), 0, "", http.StatusBadRequest, badRequest, 0},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
			store, err := storage.Open(filepath.Join(t.TempDir(), "promocodes.json"), storage.Promo{
				Code: "SALE20", DiscountType: "PERCENT", DiscountValue: 20,
				ValidFrom: now.Add(-time.Hour), ValidUntil: now.Add(time.Hour), OncePerUser: true,
			})
			if err != nil {
				t.Fatal(err)
			}

			var pricingSteps []step
			for _, current := range tt.steps {
				if current.pricingStatus != 0 {
					pricingSteps = append(pricingSteps, current)
				}
			}
			var calls atomic.Int32
			pricingService := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				index := int(calls.Add(1)) - 1
				if index >= len(pricingSteps) {
					t.Error("unexpected request to Pricing Service")
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(pricingSteps[index].pricingStatus)
				io.WriteString(w, pricingSteps[index].pricingBody)
			}))
			defer pricingService.Close()
			client := pricing.NewClient(pricingService.URL, pricingService.Client())
			handler := httpapi.NewHandler(usecase.NewApplyPromoCode(store, store, client, fixedClock{now}))

			var wantCalls int32
			for _, step := range tt.steps {
				response := httptest.NewRecorder()
				req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/apply", strings.NewReader(step.body))
				req.Header.Set("Content-Type", "application/json")
				handler.ServeHTTP(response, req)

				checkApplyResponse(t, response, step.wantStatus, step.wantBody)
				if step.pricingStatus != 0 {
					wantCalls++
				}
				if got := calls.Load(); got != wantCalls {
					t.Errorf("Pricing Service calls = %d, want %d", got, wantCalls)
				}
				usage, err := store.GetUsage(t.Context(), "SALE20", "u1")
				if err != nil {
					t.Fatal(err)
				}
				if usage.TotalUses() != step.wantUses || usage.UsedByUser() != (step.wantUses > 0) {
					t.Errorf("usage = (%d, %t), want (%d, %t)", usage.TotalUses(), usage.UsedByUser(), step.wantUses, step.wantUses > 0)
				}
			}
		})
	}
}

func TestApplyAPIRejectsUnsupportedMethod(t *testing.T) {
	handler := httpapi.NewHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/apply", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if response.Code != http.StatusMethodNotAllowed || response.Header().Get("Allow") != http.MethodPost {
		t.Errorf("GET /apply = (%d, %q), want (405, POST)", response.Code, response.Header().Get("Allow"))
	}
}

func checkApplyResponse(t *testing.T, response *httptest.ResponseRecorder, wantStatus int, wantBody string) {
	t.Helper()
	if response.Code != wantStatus {
		t.Errorf("status = %d, want %d, body = %s", response.Code, wantStatus, response.Body)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}
	var got, want map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if err := json.Unmarshal([]byte(wantBody), &want); err != nil {
		t.Fatalf("decode expected response: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("body = %s, want %s", response.Body, wantBody)
	}
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

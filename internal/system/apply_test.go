package system_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/loikx/tests-labwork5/internal/application/usecase"
	"github.com/loikx/tests-labwork5/internal/domain/model"
	"github.com/loikx/tests-labwork5/internal/infrastructure/storage"
	"github.com/loikx/tests-labwork5/internal/transport/httpapi"
)

func TestApplyPercentageDiscount(t *testing.T) {
	system := newSystem(t, nil, pricingStub{})
	status, body := system.apply("u1", "o1")
	want := applyResponse{OriginalPrice: 2000, DiscountAmount: 400, FinalPrice: 1600}
	if status != http.StatusOK || body != want {
		t.Fatalf("apply = (%d, %+v), want (200, %+v)", status, body, want)
	}
	system.checkUsage("u1", 1, true)
}

func TestApplyOncePerUser(t *testing.T) {
	system := newSystem(t, func(promo *storage.Promo) {
		promo.OncePerUser = true
	}, pricingStub{})

	system.checkApply("u1", "o1", http.StatusOK, "")
	system.checkApply("u1", "o2", http.StatusConflict, "already_used_by_user")
	system.checkApply("u2", "o3", http.StatusOK, "")
	system.checkUsage("u1", 2, true)
	system.checkUsage("u2", 2, true)
}

func TestApplyRejectsIncompatibleDiscount(t *testing.T) {
	system := newSystem(t, nil, pricingStub{discounted: "o2"})

	system.checkApply("u1", "o1", http.StatusOK, "")
	system.checkApply("u2", "o2", http.StatusConflict, "incompatible_discount")
	system.checkUsage("u1", 1, true)
	system.checkUsage("u2", 1, false)
}

func TestApplyAfterPricingServiceRecovers(t *testing.T) {
	var calls atomic.Int32
	system := newSystem(t, nil, pricingStub{fail: func() bool {
		return calls.Add(1) == 1
	}})

	system.checkApply("u1", "o1", http.StatusServiceUnavailable, "pricing_unavailable")
	system.checkUsage("u1", 0, false)
	system.checkApply("u1", "o1", http.StatusOK, "")
	system.checkUsage("u1", 1, true)
}

func TestApplyEnforcesLimitForConcurrentRequests(t *testing.T) {
	system := newSystem(t, func(promo *storage.Promo) {
		limit := int64(1)
		promo.UsageLimit = &limit
	}, pricingStub{})

	type outcome struct {
		userID string
		status int
		reason string
	}
	start := make(chan struct{})
	outcomes := make(chan outcome, 2)
	for _, id := range []string{"1", "2"} {
		go func() {
			<-start
			status, body := system.apply("u"+id, "o"+id)
			outcomes <- outcome{"u" + id, status, body.Reason}
		}()
	}
	close(start)

	successes := 0
	for range 2 {
		result := <-outcomes
		if result.status == http.StatusOK {
			successes++
			system.checkUsage(result.userID, 1, true)
			continue
		}
		if result.status != http.StatusConflict || result.reason != "usage_limit_reached" {
			t.Errorf("apply for %s = (%d, %q)", result.userID, result.status, result.reason)
		}
		system.checkUsage(result.userID, 1, false)
	}
	if successes != 1 {
		t.Errorf("successful applications = %d, want 1", successes)
	}
}

type testSystem struct {
	t    *testing.T
	path string
	url  string
}

const promoCode = "SALE20"

func newSystem(t *testing.T, customize func(*storage.Promo), pricing pricingStub) testSystem {
	t.Helper()
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	promo := storage.Promo{
		Code:          promoCode,
		DiscountType:  "PERCENT",
		DiscountValue: 20,
		ValidFrom:     now.AddDate(0, 0, -1),
		ValidUntil:    now.AddDate(0, 0, 1),
	}
	if customize != nil {
		customize(&promo)
	}
	path := filepath.Join(t.TempDir(), "promocodes.json")
	store, err := storage.Open(path, promo)
	if err != nil {
		t.Fatal(err)
	}
	apply := usecase.NewApplyPromoCode(store, store, pricing, fixedClock{now})
	server := httptest.NewServer(httpapi.NewHandler(apply))
	t.Cleanup(server.Close)
	return testSystem{t: t, path: path, url: server.URL}
}

type applyResponse struct {
	OriginalPrice  int64  `json:"original_price"`
	DiscountAmount int64  `json:"discount_amount"`
	FinalPrice     int64  `json:"final_price"`
	Reason         string `json:"reason"`
}

func (s testSystem) apply(userID, orderID string) (int, applyResponse) {
	s.t.Helper()
	request, err := json.Marshal(map[string]string{
		"code": promoCode, "user_id": userID, "order_id": orderID,
	})
	if err != nil {
		s.t.Error(err)
		return 0, applyResponse{}
	}
	response, err := http.Post(s.url+"/apply", "application/json", bytes.NewReader(request))
	if err != nil {
		s.t.Error(err)
		return 0, applyResponse{}
	}
	defer response.Body.Close()
	var body applyResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		s.t.Errorf("decode response with status %d: %v", response.StatusCode, err)
	}
	return response.StatusCode, body
}

func (s testSystem) checkApply(userID, orderID string, wantStatus int, wantReason string) {
	s.t.Helper()
	status, body := s.apply(userID, orderID)
	if status != wantStatus || body.Reason != wantReason {
		s.t.Fatalf("apply for %s/%s = (%d, %q), want (%d, %q)", userID, orderID, status, body.Reason, wantStatus, wantReason)
	}
}

func (s testSystem) checkUsage(userID string, wantTotal int64, wantUsed bool) {
	s.t.Helper()
	store, err := storage.Open(s.path)
	if err != nil {
		s.t.Fatal(err)
	}
	usage, err := store.GetUsage(s.t.Context(), promoCode, userID)
	if err != nil {
		s.t.Fatal(err)
	}
	if usage.TotalUses() != wantTotal || usage.UsedByUser() != wantUsed {
		s.t.Errorf("usage for %s = (%d, %t), want (%d, %t)", userID, usage.TotalUses(), usage.UsedByUser(), wantTotal, wantUsed)
	}
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }

type pricingStub struct {
	discounted string
	fail       func() bool
}

func (p pricingStub) GetOrderPricing(_ context.Context, id string) (model.Order, error) {
	if p.fail != nil && p.fail() {
		return nil, errors.New("pricing service is temporarily down")
	}
	return orderPricing{id: id, discounted: p.discounted == id}, nil
}

type orderPricing struct {
	id         string
	discounted bool
}

func (o orderPricing) ID() string               { return o.id }
func (o orderPricing) CurrentPrice() int64      { return 2000 }
func (o orderPricing) HasAppliedDiscount() bool { return o.discounted }

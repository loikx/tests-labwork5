package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/loikx/tests-labwork5/internal/application/usecase"
	"github.com/loikx/tests-labwork5/internal/domain/model"
)

func NewHandler(apply usecase.ApplyPromoCode) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /apply", func(w http.ResponseWriter, r *http.Request) {
		var request applyRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10))
		if err := decoder.Decode(&request); err != nil {
			writeJSON(w, http.StatusBadRequest, rejectionResponse{"invalid_request"})
			return
		}
		if decoder.Decode(new(json.RawMessage)) != io.EOF || !request.valid() {
			writeJSON(w, http.StatusBadRequest, rejectionResponse{"invalid_request"})
			return
		}
		result, err := apply.Apply(r.Context(), request.Code, request.UserID, request.OrderID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, applyResponse{
			OriginalPrice:  result.OriginalPrice(),
			DiscountAmount: result.DiscountAmount(),
			FinalPrice:     result.FinalPrice(),
		})
	})
	return mux
}

type applyRequest struct {
	Code    string `json:"code"`
	UserID  string `json:"user_id"`
	OrderID string `json:"order_id"`
}

func (r applyRequest) valid() bool {
	return strings.TrimSpace(r.Code) != "" && strings.TrimSpace(r.UserID) != "" && strings.TrimSpace(r.OrderID) != ""
}

type applyResponse struct {
	OriginalPrice  int64 `json:"original_price"`
	DiscountAmount int64 `json:"discount_amount"`
	FinalPrice     int64 `json:"final_price"`
}

type rejectionResponse struct {
	Reason string `json:"reason"`
}

func writeError(w http.ResponseWriter, err error) {
	var rejection model.Rejection
	if !errors.As(err, &rejection) {
		writeJSON(w, http.StatusInternalServerError, rejectionResponse{"internal_error"})
		return
	}
	status := http.StatusConflict
	switch rejection.Code() {
	case string(model.PromoNotFound):
		status = http.StatusNotFound
	case string(model.PricingUnavailable):
		status = http.StatusServiceUnavailable
	}
	writeJSON(w, status, rejectionResponse{rejection.Code()})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

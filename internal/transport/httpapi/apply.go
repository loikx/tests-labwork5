package httpapi

import (
	"net/http"

	"github.com/loikx/tests-labwork5/internal/application/usecase"
)

func NewHandler(apply usecase.ApplyPromoCode) http.Handler {
	return http.NotFoundHandler()
}

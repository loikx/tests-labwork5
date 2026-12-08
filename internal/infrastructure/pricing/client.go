package pricing

import (
	"context"
	"errors"
	"net/http"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

type Client struct{}

func NewClient(_ string, _ *http.Client) *Client {
	return &Client{}
}

func (*Client) GetOrderPricing(context.Context, string) (model.Order, error) {
	return nil, errors.New("pricing client is not implemented")
}

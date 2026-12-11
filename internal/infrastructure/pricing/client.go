package pricing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/loikx/tests-labwork5/internal/domain/model"
)

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string, client *http.Client) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), http: client}
}

func (c *Client) GetOrderPricing(ctx context.Context, orderID string) (model.Order, error) {
	orderPath := url.PathEscape(orderID)
	if orderPath == "." || orderPath == ".." {
		orderPath = strings.ReplaceAll(orderPath, ".", "%2E")
	}
	endpoint := c.baseURL + "/orders/" + orderPath + "/pricing"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create pricing request: %w", err)
	}
	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("request order pricing: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("pricing service returned HTTP %d", response.StatusCode)
	}

	var body struct {
		OrderID            string `json:"order_id"`
		CurrentPrice       *int64 `json:"current_price"`
		HasAppliedDiscount *bool  `json:"has_applied_discount"`
	}
	decoder := json.NewDecoder(response.Body)
	if err := decoder.Decode(&body); err != nil {
		return nil, fmt.Errorf("decode pricing response: %w", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return nil, errors.New("pricing response must contain one JSON object")
	}
	if body.OrderID == "" || body.OrderID != orderID || body.CurrentPrice == nil ||
		*body.CurrentPrice < 0 || body.HasAppliedDiscount == nil {
		return nil, errors.New("invalid order pricing")
	}
	return orderPricing{body.OrderID, *body.CurrentPrice, *body.HasAppliedDiscount}, nil
}

type orderPricing struct {
	id         string
	price      int64
	discounted bool
}

func (o orderPricing) ID() string               { return o.id }
func (o orderPricing) CurrentPrice() int64      { return o.price }
func (o orderPricing) HasAppliedDiscount() bool { return o.discounted }

// Package client is a small typed client for the QuickCart API.
// Tests use it for readable happy paths, and use Do for raw requests when they
// need to send malformed input or inspect the status code directly.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Product struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Price   float64 `json:"price"`
	Stock   int     `json:"stock"`
	InStock bool    `json:"inStock"`
}

type ProductList struct {
	Items []Product `json:"items"`
	Total int       `json:"total"`
}

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

type Session struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type LineItem struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type OrderLine struct {
	ProductID string  `json:"productId"`
	Name      string  `json:"name"`
	UnitPrice float64 `json:"unitPrice"`
	Quantity  int     `json:"quantity"`
}

type Order struct {
	ID        string      `json:"id"`
	UserID    string      `json:"userId"`
	Items     []OrderLine `json:"items"`
	Total     float64     `json:"total"`
	Currency  string      `json:"currency"`
	Status    string      `json:"status"`
	CreatedAt time.Time   `json:"createdAt"`
}

// APIError is the API's error envelope: {"error":{"code":"...","message":"..."}}.
type APIError struct {
	Status  int
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("HTTP %d %s: %s", e.Status, e.Code, e.Message)
}

type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

func New(baseURL string) *Client {
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), HTTP: &http.Client{Timeout: 10 * time.Second}}
}

// WithToken returns a copy of the client that sends the given bearer token.
func (c *Client) WithToken(token string) *Client {
	cp := *c
	cp.Token = token
	return &cp
}

// Do sends a raw request. body may be nil, a string (sent as-is) or any value (sent as JSON).
func (c *Client) Do(ctx context.Context, method, path string, body any) (*http.Response, []byte, error) {
	var r io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		r = strings.NewReader(b)
	default:
		buf, err := json.Marshal(b)
		if err != nil {
			return nil, nil, err
		}
		r = bytes.NewReader(buf)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, r)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Accept", "application/json")
	if r != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	return res, data, err
}

func call[T any](ctx context.Context, c *Client, method, path string, body any, want int) (*T, error) {
	res, data, err := c.Do(ctx, method, path, body)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != want {
		var env struct {
			Error APIError `json:"error"`
		}
		_ = json.Unmarshal(data, &env)
		env.Error.Status = res.StatusCode
		return nil, &env.Error
	}
	var out T
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields() // a new or renamed field fails the test: the schema is part of the API
	if err := dec.Decode(&out); err != nil {
		return nil, fmt.Errorf("decode %s %s: %w (body: %s)", method, path, err, data)
	}
	return &out, nil
}

func (c *Client) Login(ctx context.Context, email, password string) (*Session, error) {
	return call[Session](ctx, c, http.MethodPost, "/api/login", map[string]string{"email": email, "password": password}, http.StatusOK)
}

func (c *Client) ListProducts(ctx context.Context, q string) (*ProductList, error) {
	return call[ProductList](ctx, c, http.MethodGet, "/api/products?q="+url.QueryEscape(q), nil, http.StatusOK)
}

func (c *Client) GetProduct(ctx context.Context, id string) (*Product, error) {
	return call[Product](ctx, c, http.MethodGet, "/api/products/"+url.PathEscape(id), nil, http.StatusOK)
}

func (c *Client) CreateOrder(ctx context.Context, items ...LineItem) (*Order, error) {
	return call[Order](ctx, c, http.MethodPost, "/api/orders", map[string]any{"items": items}, http.StatusCreated)
}

func (c *Client) GetOrder(ctx context.Context, id string) (*Order, error) {
	return call[Order](ctx, c, http.MethodGet, "/api/orders/"+url.PathEscape(id), nil, http.StatusOK)
}

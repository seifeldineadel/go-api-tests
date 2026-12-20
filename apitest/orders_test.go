package apitest

import (
	"math"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/seifeldineadel/go-api-tests/client"
)

func TestCreateOrder(t *testing.T) {
	t.Parallel()
	shopper := signIn(t, alex)

	t.Run("total is computed server-side from catalogue prices", func(t *testing.T) {
		t.Parallel()
		before := time.Now().Add(-time.Minute)
		o, err := shopper.CreateOrder(ctx(t), client.LineItem{ProductID: "p1", Quantity: 2}, client.LineItem{ProductID: "p2", Quantity: 1})
		if err != nil {
			t.Fatal(err)
		}
		if want := 2*89.0 + 34.5; math.Abs(o.Total-want) > 0.001 {
			t.Errorf("total = %v, want %v", o.Total, want)
		}
		if o.Status != "CONFIRMED" || o.Currency != "USD" || len(o.Items) != 2 {
			t.Errorf("unexpected order %+v", o)
		}
		if o.CreatedAt.Before(before) || !uuidRE.MatchString(o.ID) {
			t.Errorf("bad id/createdAt: %s %s", o.ID, o.CreatedAt)
		}
	})

	t.Run("an order can be read back by its owner", func(t *testing.T) {
		t.Parallel()
		o, err := shopper.CreateOrder(ctx(t), client.LineItem{ProductID: "p2", Quantity: 1})
		if err != nil {
			t.Fatal(err)
		}
		got, err := shopper.GetOrder(ctx(t), o.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != o.ID || got.Total != o.Total {
			t.Errorf("read back %+v, created %+v", got, o)
		}
	})

	t.Run("another user cannot read it (IDOR)", func(t *testing.T) {
		t.Parallel()
		o, err := shopper.CreateOrder(ctx(t), client.LineItem{ProductID: "p1", Quantity: 1})
		if err != nil {
			t.Fatal(err)
		}
		_, err = signIn(t, sam).GetOrder(ctx(t), o.ID)
		// 404 rather than 403: the API must not even confirm that the order exists.
		wantAPIError(t, err, http.StatusNotFound, "not_found")
	})
}

func TestCreateOrderRejects(t *testing.T) {
	t.Parallel()
	shopper := signIn(t, alex)

	cases := []struct {
		name   string
		c      *client.Client
		items  []client.LineItem
		status int
		code   string
	}{
		{"no session", api(), []client.LineItem{{ProductID: "p1", Quantity: 1}}, http.StatusUnauthorized, "unauthorized"},
		{"forged token", api().WithToken("00000000-0000-4000-8000-000000000000"), []client.LineItem{{ProductID: "p1", Quantity: 1}}, http.StatusUnauthorized, "unauthorized"},
		{"empty cart", shopper, []client.LineItem{}, http.StatusBadRequest, "invalid_body"},
		{"unknown product", shopper, []client.LineItem{{ProductID: "nope", Quantity: 1}}, http.StatusBadRequest, "unknown_product"},
		{"out of stock", shopper, []client.LineItem{{ProductID: "p4", Quantity: 1}}, http.StatusConflict, "out_of_stock"},
		// boundary values: valid range is 1..10
		{"quantity 0", shopper, []client.LineItem{{ProductID: "p1", Quantity: 0}}, http.StatusBadRequest, "invalid_quantity"},
		{"quantity -1", shopper, []client.LineItem{{ProductID: "p1", Quantity: -1}}, http.StatusBadRequest, "invalid_quantity"},
		{"quantity 11", shopper, []client.LineItem{{ProductID: "p1", Quantity: 11}}, http.StatusBadRequest, "invalid_quantity"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := tc.c.CreateOrder(ctx(t), tc.items...)
			wantAPIError(t, err, tc.status, tc.code)
		})
	}

	t.Run("quantity 10 (upper boundary) is accepted", func(t *testing.T) {
		t.Parallel()
		if _, err := shopper.CreateOrder(ctx(t), client.LineItem{ProductID: "p2", Quantity: 10}); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("fractional quantity is rejected", func(t *testing.T) {
		t.Parallel()
		res, _, err := shopper.Do(ctx(t), http.MethodPost, "/api/orders", `{"items":[{"productId":"p1","quantity":1.5}]}`)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("status = %d, want 400", res.StatusCode)
		}
	})
}

// TestNoOversellingUnderConcurrency fires more simultaneous orders for the
// 27-inch monitor than there is stock. Exactly `stock` must succeed, the rest
// must get 409, and stock must end at 0, never below. This is the race
// condition that loses money in a flash sale, and Go's goroutines make it cheap
// to test. It owns p3, so no other test orders that product.
func TestNoOversellingUnderConcurrency(t *testing.T) {
	start, err := api().GetProduct(ctx(t), "p3")
	if err != nil {
		t.Fatal(err)
	}
	stock := start.Stock
	if stock == 0 {
		t.Skip("p3 already sold out; run against fresh data")
	}

	buyers := []*client.Client{signIn(t, alex), signIn(t, sam)}
	attempts := stock * 3

	var (
		wg              sync.WaitGroup
		mu              sync.Mutex
		created, sold   int
		unexpectedFails []error
	)
	gate := make(chan struct{})
	for i := range attempts {
		wg.Go(func() {
			<-gate // release every goroutine at once
			_, err := buyers[i%len(buyers)].CreateOrder(ctx(t), client.LineItem{ProductID: "p3", Quantity: 1})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				created++
			case isAPIError(err, http.StatusConflict, "out_of_stock"):
				sold++
			default:
				unexpectedFails = append(unexpectedFails, err)
			}
		})
	}
	close(gate)
	wg.Wait()

	for _, e := range unexpectedFails {
		t.Errorf("unexpected error: %v", e)
	}
	if created != stock {
		t.Errorf("%d orders succeeded for %d units in stock (oversold or undersold)", created, stock)
	}
	if created+sold != attempts {
		t.Errorf("created %d + rejected %d != attempts %d", created, sold, attempts)
	}
	end, err := api().GetProduct(ctx(t), "p3")
	if err != nil {
		t.Fatal(err)
	}
	if end.Stock != 0 || end.InStock {
		t.Errorf("after selling out: stock=%d inStock=%v, want 0/false", end.Stock, end.InStock)
	}
}

func isAPIError(err error, status int, code string) bool {
	e, ok := err.(*client.APIError)
	return ok && e.Status == status && e.Code == code
}

package apitest

import (
	"net/http"
	"strings"
	"testing"
)

func TestProductCatalogue(t *testing.T) {
	t.Parallel()

	t.Run("list is consistent", func(t *testing.T) {
		t.Parallel()
		list, err := api().ListProducts(ctx(t), "")
		if err != nil {
			t.Fatal(err)
		}
		if list.Total != len(list.Items) || list.Total == 0 {
			t.Fatalf("total %d does not match %d items", list.Total, len(list.Items))
		}
		seen := map[string]bool{}
		for _, p := range list.Items {
			if seen[p.ID] {
				t.Errorf("duplicate product id %s", p.ID)
			}
			seen[p.ID] = true
			if p.Price <= 0 {
				t.Errorf("%s has non-positive price %v", p.ID, p.Price)
			}
			if p.InStock != (p.Stock > 0) {
				t.Errorf("%s: inStock=%v but stock=%d", p.ID, p.InStock, p.Stock)
			}
		}
	})

	searches := []struct {
		q       string
		wantIDs []string
	}{
		{"monitor", []string{"p3"}},
		{"USB", []string{"p2"}}, // case-insensitive
		{"zzz-no-match", nil},
	}
	for _, s := range searches {
		t.Run("search "+s.q, func(t *testing.T) {
			t.Parallel()
			list, err := api().ListProducts(ctx(t), s.q)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, p := range list.Items {
				got = append(got, p.ID)
				if !strings.Contains(strings.ToLower(p.Name), strings.ToLower(s.q)) {
					t.Errorf("%q matched unrelated product %q", s.q, p.Name)
				}
			}
			if strings.Join(got, ",") != strings.Join(s.wantIDs, ",") {
				t.Errorf("search %q = %v, want %v", s.q, got, s.wantIDs)
			}
		})
	}

	t.Run("get by id matches the list", func(t *testing.T) {
		t.Parallel()
		p, err := api().GetProduct(ctx(t), "p1")
		if err != nil {
			t.Fatal(err)
		}
		if p.Name != "Mechanical keyboard" || p.Price != 89 {
			t.Errorf("unexpected product %+v", p)
		}
	})

	t.Run("unknown id is 404", func(t *testing.T) {
		t.Parallel()
		_, err := api().GetProduct(ctx(t), "does-not-exist")
		wantAPIError(t, err, http.StatusNotFound, "not_found")
	})
}

package main

import "testing"

func TestQuoteLimits(t *testing.T) {
	cases := []struct {
		sku       string
		n         int
		d         int64
		approval  bool
		wantTotal int64
		wantErr   string
	}{
		{"KB-100", 2, 500, false, 38800, ""}, {"KB-100", 2, 3000, true, 33800, ""}, {"KB-100", 6, 0, true, 119400, ""}, {"KB-100", 0, 0, false, 0, "quantity_out_of_range"}, {"KB-100", 21, 0, false, 0, "quantity_out_of_range"}, {"KB-100", 1, -1, false, 0, "discount_out_of_range"}, {"KB-100", 1, 19900, false, 0, "discount_out_of_range"}, {"KB-999", 1, 0, false, 0, "product_not_found"},
	}
	for _, c := range cases {
		q, err := BuildQuote(Products(), c.sku, c.n, c.d)
		if c.wantErr != "" {
			if err == nil || err.Error() != c.wantErr {
				t.Fatalf("%+v: %v", c, err)
			}
			continue
		}
		if err != nil || q.RequiresApproval != c.approval || q.TotalCents != c.wantTotal {
			t.Fatalf("%+v => %+v %v", c, q, err)
		}
	}
}

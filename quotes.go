package main

import "errors"

type Quote struct {
	SKU              string
	UnitPriceCents   int64
	Quantity         int
	TotalCents       int64
	RequiresApproval bool
	Reason           string
}

func BuildQuote(products Catalog, sku string, quantity int, discountCents int64) (Quote, error) {
	p, ok := products[sku]
	if !ok {
		return Quote{}, errors.New("product_not_found")
	}
	if quantity < 1 || quantity > 20 {
		return Quote{}, errors.New("quantity_out_of_range")
	}
	if discountCents < 0 || discountCents >= p.PriceCents {
		return Quote{}, errors.New("discount_out_of_range")
	}
	total := (p.PriceCents - discountCents) * int64(quantity)
	q := Quote{SKU: sku, UnitPriceCents: p.PriceCents - discountCents, Quantity: quantity, TotalCents: total}
	if discountCents > 2000 {
		q.RequiresApproval = true
		q.Reason = "discount_limit"
	}
	if total > 100000 {
		q.RequiresApproval = true
		if q.Reason != "" {
			q.Reason += "+"
		}
		q.Reason += "total_limit"
	}
	return q, nil
}

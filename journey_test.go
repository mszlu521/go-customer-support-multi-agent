package main

import (
	"context"
	"path/filepath"
	"testing"
)

func TestCustomerSupportJourney(t *testing.T) {
	id := Customer("s-1")
	if Classify("键盘还有现货吗") != IntentStock || RouteSingle(IntentStock).Agent != "presales" {
		t.Fatal("stock route")
	}
	p := ProductReply(Products(), "KB-100")
	if p.Blocked || len(p.Citations) != 3 {
		t.Fatal(p)
	}
	current := StockReply(Products(), Snapshot{"10:03", map[string]int{"KB-100": 0}}, "KB-100")
	if current.Blocked || current.Citations[0].Value != "0" {
		t.Fatal(current)
	}
	order := OrderReply(Orders(), id, "O-1001")
	other := id
	other.UserID = "u-2"
	if order.Blocked || !OrderReply(Orders(), other, "O-1001").Blocked {
		t.Fatal(order)
	}
	hand, err := BuildHandoff(id, RouteSingle(IntentOrder), order)
	if err != nil || len(hand.AllowedActions) != 1 {
		t.Fatal(hand, err)
	}
	quote, err := BuildQuote(Products(), "KB-100", 2, 500)
	if err != nil || quote.TotalCents != 38800 {
		t.Fatal(quote, err)
	}
	path := filepath.Join(t.TempDir(), "handoff.jsonl")
	if err = SaveHandoff(path, hand); err != nil {
		t.Fatal(err)
	}
	if got, e := LoadHandoff(path, id); e != nil || got.Intent != "order" {
		t.Fatal(got, e)
	}
	stream, cancel := context.WithCancel(context.Background())
	ch := Stream(stream, []string{"已发送", "取消后不发"})
	first := <-ch
	cancel()
	count := 0
	for range ch {
		count++
	}
	if first != "已发送" || count != 0 {
		t.Fatal(first, count)
	}
}

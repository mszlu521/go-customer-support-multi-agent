package main

import "testing"

func TestStock(t *testing.T) {
	p := Products()
	s := Snapshot{"10:00", map[string]int{"KB-100": 8, "MS-200": 0}}
	old := StockReply(p, s, "KB-100")
	s.At = "10:03"
	s.Counts["KB-100"] = 0
	now := StockReply(p, s, "KB-100")
	delete(s.Counts, "KB-100")
	missing := StockReply(p, s, "KB-100")
	t.Log(old.Text, now.Text, missing.Text)
	if old.Text != "10:00 键盘 K100 可售 8 件。" || now.Text != "10:03 键盘 K100 可售 0 件。" || now.Blocked || len(now.Citations) != 3 || now.Citations[0].Value != "0" {
		t.Fatal(old, now)
	}
	if !missing.Blocked || !missing.NeedsHuman || len(missing.Citations) != 0 {
		t.Fatal(missing)
	}
}

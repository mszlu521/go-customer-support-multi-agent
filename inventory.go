package main

import "fmt"

type Snapshot struct {
	At     string
	Counts map[string]int
}

func StockReply(products Catalog, s Snapshot, sku string) Reply {
	p, ok := products[sku]
	if !ok {
		return Stop("请确认商品编号。")
	}
	n, ok := s.Counts[sku]
	if !ok || n < 0 || s.At == "" {
		return Stop("库存暂时查不到。")
	}
	return Reply{Text: fmt.Sprintf("%s %s 可售 %d 件。", s.At, p.Name, n),
		Citations: []Citation{{sku, "Available", fmt.Sprint(n)}, {sku, "At", s.At}, {sku, "Name", p.Name}}}
}

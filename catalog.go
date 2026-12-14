package main

import (
	"fmt"
	"strings"
)

type Product struct {
	SKU, Name, Connection string
	PriceCents            int64
}
type Catalog map[string]Product

func Products() Catalog {
	return Catalog{
		"KB-100": {SKU: "KB-100", Name: "键盘 K100", Connection: "USB-C", PriceCents: 19900},
		"MS-200": {SKU: "MS-200", Name: "鼠标 M200", Connection: "2.4G", PriceCents: 12900},
	}
}

type Citation struct{ Key, Field, Value string }
type Reply struct {
	Text                string
	Citations           []Citation
	NeedsHuman, Blocked bool
}

func Stop(message string) Reply { return Reply{Text: message, NeedsHuman: true, Blocked: true} }
func ProductReply(products Catalog, sku string) Reply {
	p, ok := products[strings.ToUpper(strings.TrimSpace(sku))]
	if !ok {
		return Stop("请确认商品编号。")
	}
	return Reply{Text: fmt.Sprintf("%s，%s，售价 %d.%02d 元。", p.Name, p.Connection, p.PriceCents/100, p.PriceCents%100),
		Citations: []Citation{{p.SKU, "Name", p.Name}, {p.SKU, "Connection", p.Connection}, {p.SKU, "PriceCents", fmt.Sprint(p.PriceCents)}}}
}

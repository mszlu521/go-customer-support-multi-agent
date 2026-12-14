package main

import (
	"fmt"
	"strings"
)

type Order struct {
	ID, Tenant, UserID, SKU, Status, Tracking string
	Quantity                                  int
}
type OrderKey struct {
	Tenant string
	ID     string
}

type OrderBook map[OrderKey]Order

func Orders() OrderBook {
	return OrderBook{
		{Tenant: "shop-a", ID: "O-1001"}: {ID: "O-1001", Tenant: "shop-a", UserID: "u-1", SKU: "KB-100", Status: "shipping", Tracking: "SF123", Quantity: 1},
		{Tenant: "shop-b", ID: "O-1001"}: {ID: "O-1001", Tenant: "shop-b", UserID: "u-2", SKU: "MS-200", Status: "packed", Tracking: "YT456", Quantity: 1},
	}
}
func OrderReply(book OrderBook, id Identity, orderID string) Reply {
	key := OrderKey{Tenant: id.Tenant, ID: strings.ToUpper(strings.TrimSpace(orderID))}
	o, ok := book[key]
	if !ok || o.Tenant != id.Tenant || o.UserID != id.UserID {
		return Stop("查不到属于当前账号的订单。")
	}
	return Reply{Text: fmt.Sprintf("订单 %s 状态：%s，物流单号：%s。", o.ID, o.Status, o.Tracking), Citations: []Citation{{o.ID, "Status", o.Status}, {o.ID, "Tracking", o.Tracking}}}
}

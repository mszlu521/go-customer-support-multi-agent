package main

import "strings"

type Role string

const (
	RoleCustomer Role = "customer"
	RoleAgent    Role = "agent"
)

type Identity struct {
	SessionID, UserID, Tenant string
	Role                      Role
}
type Intent string

const (
	IntentProduct   Intent = "product"
	IntentStock     Intent = "stock"
	IntentOrder     Intent = "order"
	IntentComplaint Intent = "complaint"
	IntentUnknown   Intent = "unknown"
)

func Classify(text string) Intent {
	t := strings.TrimSpace(text)
	switch {
	case strings.Contains(t, "退货") || strings.Contains(t, "投诉") || strings.Contains(t, "赔偿"):
		return IntentComplaint
	case strings.Contains(t, "库存") || strings.Contains(t, "有货") || strings.Contains(t, "现货"):
		return IntentStock
	case strings.Contains(t, "订单") || strings.Contains(t, "物流") || strings.Contains(t, "快递"):
		return IntentOrder
	case strings.Contains(t, "参数") || strings.Contains(t, "价格") || strings.Contains(t, "键盘") || strings.Contains(t, "鼠标"):
		return IntentProduct
	default:
		return IntentUnknown
	}
}

func Customer(session string) Identity {
	return Identity{SessionID: session, UserID: "u-1", Tenant: "shop-a", Role: RoleCustomer}
}

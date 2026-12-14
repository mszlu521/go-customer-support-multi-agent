package main

type Route struct {
	Intent Intent
	Agent  string
	Reason string
}

func RouteSingle(intent Intent) Route {
	switch intent {
	case IntentProduct:
		return Route{intent, "presales", "商品参数和价格"}
	case IntentStock:
		return Route{intent, "presales", "实时库存"}
	case IntentOrder:
		return Route{intent, "after_sales", "订单与物流"}
	case IntentComplaint:
		return Route{intent, "complaint", "投诉和赔偿规则"}
	default:
		return Route{intent, "human", "无法确定问题类型"}
	}
}

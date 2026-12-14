package main

import (
	"errors"
	"strings"
)

type HandoffContext struct {
	SessionID, UserID, Tenant, Intent, Summary string
	Facts                                      []Citation
	AllowedActions                             []string
}

func BuildHandoff(id Identity, route Route, reply Reply) (HandoffContext, error) {
	if id.SessionID == "" || id.UserID == "" || id.Tenant == "" {
		return HandoffContext{}, errors.New("identity_required")
	}
	minimumFacts := map[Intent]int{IntentProduct: 3, IntentStock: 3, IntentOrder: 2}[route.Intent]
	if reply.Blocked || len(reply.Citations) < minimumFacts {
		return HandoffContext{}, errors.New("verified_facts_required")
	}
	actions := []string{}
	summary := ""
	switch route.Intent {
	case IntentProduct:
		actions = []string{"read_product"}
		summary = "商品咨询待处理；商品事实见引用。"
	case IntentStock:
		actions = []string{"read_stock"}
		summary = "库存咨询待处理；带时间的库存事实见引用。"
	case IntentOrder:
		actions = []string{"read_owned_order"}
		summary = "订单物流待处理；已授权的订单事实见引用。"
	case IntentComplaint:
		actions = []string{"request_human_review"}
		summary = "投诉待人工复核；尚未承诺退款或赔偿。"
	default:
		return HandoffContext{}, errors.New("unsupported_intent")
	}
	facts := append([]Citation(nil), reply.Citations...)
	return HandoffContext{id.SessionID, id.UserID, id.Tenant, string(route.Intent), summary, facts, actions}, nil
}

func BuildHumanReview(id Identity, intent Intent, reason string) (HandoffContext, error) {
	if id.SessionID == "" || id.UserID == "" || id.Tenant == "" {
		return HandoffContext{}, errors.New("identity_required")
	}
	if strings.TrimSpace(reason) == "" {
		return HandoffContext{}, errors.New("review_reason_required")
	}
	return HandoffContext{
		SessionID:      id.SessionID,
		UserID:         id.UserID,
		Tenant:         id.Tenant,
		Intent:         string(intent),
		Summary:        "自动处理未完成，需人工复核（" + reason + "）。",
		AllowedActions: []string{"request_human_review"},
	}, nil
}

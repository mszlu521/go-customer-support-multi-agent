package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

const maxAgentTurns = 3

type AgentTurn struct {
	Route       Route
	Reply       Reply
	Draft       string
	Handoff     HandoffContext
	NeedsHuman  bool
	FailureCode string
}

type agentAction struct {
	Action  string `json:"action"`
	SKU     string `json:"sku,omitempty"`
	OrderID string `json:"order_id,omitempty"`
	Text    string `json:"text,omitempty"`
}

var tokenPattern = regexp.MustCompile(`[A-Za-z]+-[0-9]+`)
var orderPattern = regexp.MustCompile(`O-[0-9]+`)

var toolsByIntent = map[Intent]map[string]bool{
	IntentProduct:   {"read_product": true},
	IntentStock:     {"read_stock": true},
	IntentOrder:     {"read_owned_order": true},
	IntentComplaint: {"request_human_review": true},
}

func HandleWithAgents(ctx context.Context, id Identity, question string, client ModelClient) (AgentTurn, error) {
	if id.Role != RoleCustomer || id.SessionID == "" || id.UserID == "" || id.Tenant == "" {
		return AgentTurn{NeedsHuman: true, FailureCode: "identity_required"}, errors.New("identity_required")
	}
	intent, err := ClassifyWithModel(ctx, client, question)
	if err != nil {
		return AgentTurn{NeedsHuman: true, FailureCode: "intent_model_failed"}, err
	}
	route := RouteSingle(intent)
	turn := AgentTurn{Route: route}
	if intent == IntentUnknown {
		turn.NeedsHuman = true
		turn.FailureCode = "intent_unknown"
		return turn, nil
	}

	toolUsed := false
	toolResult := "尚未查询业务数据。"
	for step := 0; step < maxAgentTurns; step++ {
		content, err := client.Complete(ctx, specialistPrompt(intent), agentInput(question, toolResult))
		if err != nil {
			turn.NeedsHuman = true
			turn.FailureCode = "specialist_model_failed"
			return turn, nil
		}
		action, err := parseAgentAction(content)
		if err != nil {
			turn.NeedsHuman = true
			turn.FailureCode = "invalid_agent_output"
			return turn, nil
		}
		if action.Action == "answer" {
			if !toolUsed || strings.TrimSpace(action.Text) == "" {
				turn.NeedsHuman = true
				turn.FailureCode = "verified_tool_result_required"
				return turn, nil
			}
			turn.Draft = strings.TrimSpace(action.Text)
			handoff, err := BuildHandoff(id, route, turn.Reply)
			if err != nil {
				turn.Draft = ""
				turn.NeedsHuman = true
				turn.FailureCode = "handoff_rejected"
				return turn, nil
			}
			turn.Handoff = handoff
			return turn, nil
		}
		if !toolsByIntent[intent][action.Action] || toolUsed {
			turn.NeedsHuman = true
			turn.FailureCode = "tool_not_allowed_or_repeated"
			return turn, nil
		}
		reply, err := executeAgentTool(id, intent, action)
		if err != nil {
			turn.NeedsHuman = true
			turn.FailureCode = "tool_execution_failed"
			return turn, nil
		}
		turn.Reply = reply
		if reply.Blocked {
			turn.NeedsHuman = true
			turn.FailureCode = "facts_blocked"
			return turn, nil
		}
		toolUsed = true
		toolResult = renderFacts(reply)
	}
	turn.NeedsHuman = true
	turn.FailureCode = "agent_turn_limit"
	return turn, nil
}

func agentInput(question, toolResult string) string {
	return "顾客问题：" + question + "\n已执行工具的返回结果：\n" + toolResult + "\n\n只返回 JSON。需要查询时返回 {\"action\":\"工具名\",\"sku\":\"商品编号\"} 或 {\"action\":\"read_owned_order\",\"order_id\":\"订单编号\"}；完成回答时返回 {\"action\":\"answer\",\"text\":\"中文答复\"}。"
}

func parseAgentAction(content string) (agentAction, error) {
	var action agentAction
	decoder := json.NewDecoder(strings.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&action); err != nil {
		return action, fmt.Errorf("invalid_agent_action: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return action, errors.New("invalid_agent_action: trailing content")
	}
	if strings.TrimSpace(action.Action) == "" {
		return action, errors.New("invalid_agent_action: action required")
	}
	return action, nil
}

func executeAgentTool(id Identity, intent Intent, action agentAction) (Reply, error) {
	if !toolsByIntent[intent][action.Action] {
		return Reply{}, errors.New("tool_not_allowed")
	}
	switch action.Action {
	case "read_product":
		return ProductReply(Products(), action.SKU), nil
	case "read_stock":
		return StockReply(Products(), Snapshot{"2026-12-14 10:00", map[string]int{"KB-100": 8, "MS-200": 0}}, action.SKU), nil
	case "read_owned_order":
		return OrderReply(Orders(), id, action.OrderID), nil
	case "request_human_review":
		return Reply{Text: "需要人工复核；系统未执行退款或赔偿。"}, nil
	default:
		return Reply{}, errors.New("unsupported_tool")
	}
}

func specialistPrompt(intent Intent) string {
	base := "你是电商客服专员。每轮只返回一个 JSON 对象，不要 Markdown。只能使用下列分配给你的工具。读取业务数据后再回答；答案只依据工具结果，数据不足时说明无法确认。不要执行退款、赔偿、改价、下单等操作。"
	switch intent {
	case IntentProduct:
		return base + "你负责商品参数与价格。唯一工具是 read_product，参数 sku。"
	case IntentStock:
		return base + "你负责库存。唯一工具是 read_stock，参数 sku。答复必须保留采集时间。"
	case IntentOrder:
		return base + "你负责订单与物流。唯一工具是 read_owned_order，参数 order_id。权限由服务端检查。"
	case IntentComplaint:
		return base + "你负责投诉受理。唯一工具是 request_human_review。不得承诺退款或赔偿。"
	default:
		return base + "没有可用工具。"
	}
}

func renderFacts(reply Reply) string {
	var b strings.Builder
	b.WriteString(reply.Text)
	for _, fact := range reply.Citations {
		fmt.Fprintf(&b, "\n%s.%s=%s", fact.Key, fact.Field, fact.Value)
	}
	return b.String()
}

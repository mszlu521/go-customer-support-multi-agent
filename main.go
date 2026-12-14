package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"
)

func containsAction(actions []string, target string) bool {
	for _, action := range actions {
		if action == target {
			return true
		}
	}
	return false
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("用法: go run . ask 会话编号 问题 | product SKU | stock SKU | order 会话编号 订单编号 | handoff-save 文件 会话编号 问题 [SKU或订单编号] | handoff-load 文件 会话编号 | stream show|cancel | quote SKU 数量 优惠分")
		return
	}
	switch os.Args[1] {
	case "ask":
		if len(os.Args) != 4 {
			break
		}
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		client := ModelClient{BaseURL: os.Getenv("AI_BASE_URL"), APIKey: os.Getenv("AI_API_KEY"), Model: os.Getenv("AI_MODEL")}
		id := Customer(os.Args[2])
		turn, err := HandleWithAgents(ctx, id, os.Args[3], client)
		if err != nil {
			turn.NeedsHuman = true
			if turn.FailureCode == "" {
				turn.FailureCode = "request_failed"
			}
		}
		if turn.Route.Intent == "" {
			turn.Route = RouteSingle(IntentUnknown)
		}
		if turn.NeedsHuman || containsAction(turn.Handoff.AllowedActions, "request_human_review") {
			record := turn.Handoff
			if turn.NeedsHuman {
				record, err = BuildHumanReview(id, turn.Route.Intent, turn.FailureCode)
				if err != nil {
					fmt.Printf("无法保存人工复核请求：%v\n", err)
					return
				}
			}
			path := os.Getenv("AI_HANDOFF_PATH")
			if path == "" {
				path = "human-handoff.jsonl"
			}
			if err = SaveHandoff(path, record); err != nil {
				fmt.Printf("无法保存人工复核请求：%v\n", err)
				return
			}
			fmt.Printf("人工复核请求已写入 %s（session=%s intent=%s）\n", path, record.SessionID, record.Intent)
			if turn.NeedsHuman {
				fmt.Printf("自动处理已停止（%s）。\n", turn.FailureCode)
			} else {
				fmt.Println(turn.Draft)
			}
			return
		}
		if err != nil {
			fmt.Printf("需要人工处理（%s）。\n", turn.FailureCode)
			return
		}
		fmt.Printf("处理队列：%s\n%s\n", turn.Route.Agent, turn.Draft)
		return
	case "product":
		if len(os.Args) != 3 {
			break
		}
		PrintReply(ProductReply(Products(), os.Args[2]))
		return
	case "stock":
		if len(os.Args) != 3 {
			break
		}
		PrintReply(StockReply(Products(), Snapshot{"2026-12-14 10:00", map[string]int{"KB-100": 8, "MS-200": 0}}, os.Args[2]))
		return
	case "order":
		if len(os.Args) != 4 {
			break
		}
		PrintReply(OrderReply(Orders(), Customer(os.Args[2]), os.Args[3]))
		return
	case "handoff-save":
		if len(os.Args) != 5 && len(os.Args) != 6 {
			break
		}
		id := Customer(os.Args[3])
		route := RouteSingle(Classify(os.Args[4]))
		reply := Reply{}
		if route.Intent == IntentProduct || route.Intent == IntentStock || route.Intent == IntentOrder {
			if len(os.Args) != 6 {
				fmt.Println("商品、库存或订单交接还需要 SKU 或订单编号")
				return
			}
			switch route.Intent {
			case IntentProduct:
				reply = ProductReply(Products(), os.Args[5])
			case IntentStock:
				reply = StockReply(Products(), Snapshot{"2026-12-14 10:00", map[string]int{"KB-100": 8, "MS-200": 0}}, os.Args[5])
			case IntentOrder:
				reply = OrderReply(Orders(), id, os.Args[5])
			}
			if reply.Blocked {
				PrintReply(reply)
				return
			}
		} else if len(os.Args) != 5 {
			fmt.Println("投诉交接不接收商品或订单编号")
			return
		}
		record, err := BuildHandoff(id, route, reply)
		if err == nil {
			err = SaveHandoff(os.Args[2], record)
		}
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("已保存人工接管记录：session=%s intent=%s actions=%v\n", record.SessionID, record.Intent, record.AllowedActions)
		return
	case "handoff-load":
		if len(os.Args) != 4 {
			break
		}
		record, err := LoadHandoff(os.Args[2], Customer(os.Args[3]))
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("session=%s user=%s intent=%s actions=%v summary=%s\n", record.SessionID, record.UserID, record.Intent, record.AllowedActions, record.Summary)
		return
	case "stream":
		if len(os.Args) != 3 {
			break
		}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		parts := []string{"商品参数来自 KB-100。", "当前可售 8 件。", "下单前需重新确认库存。"}
		ch := Stream(ctx, parts)
		i := 0
		for v := range ch {
			fmt.Println(v)
			if os.Args[2] == "cancel" && i == 0 {
				cancel()
			}
			i++
		}
		return
	case "quote":
		if len(os.Args) != 5 {
			break
		}
		n, e1 := strconv.Atoi(os.Args[3])
		d, e2 := strconv.ParseInt(os.Args[4], 10, 64)
		if e1 != nil || e2 != nil {
			fmt.Println("数量和优惠必须是整数")
			return
		}
		q, err := BuildQuote(Products(), os.Args[2], n, d)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("sku=%s quantity=%d unit=%d total=%d approval=%t reason=%s\n", q.SKU, q.Quantity, q.UnitPriceCents, q.TotalCents, q.RequiresApproval, q.Reason)
		return
	default:
		if len(os.Args) == 3 {
			id := Customer(os.Args[1])
			r := RouteSingle(Classify(os.Args[2]))
			fmt.Printf("%s %s -> %s (%s)\n", id.SessionID, r.Intent, r.Agent, r.Reason)
			return
		}
	}
	fmt.Println("参数不完整，请按用法提供文件、编号和问题。")
}

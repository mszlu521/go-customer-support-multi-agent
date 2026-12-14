package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestHandleWithAgentsRunsIntentToolAnswerLoop(t *testing.T) {
	var calls atomic.Int32
	var agentSystem, answerInput string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request chatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch calls.Add(1) {
		case 1:
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"intent\":\"stock\"}"}}]}`))
		case 2:
			agentSystem = request.Messages[0].Content
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"action\":\"read_stock\",\"sku\":\"KB-100\"}"}}]}`))
		default:
			answerInput = request.Messages[1].Content
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"action\":\"answer\",\"text\":\"KB-100 当前可售 8 件，数据更新时间为 2026-12-14 10:00。\"}"}}]}`))
		}
	}))
	defer server.Close()

	turn, err := HandleWithAgents(context.Background(), Customer("s-1"), "KB-100 还有现货吗", ModelClient{BaseURL: server.URL, Model: "test", HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 || turn.Route.Agent != "presales" || turn.Draft == "" || turn.NeedsHuman {
		t.Fatalf("unexpected turn: calls=%d turn=%#v", calls.Load(), turn)
	}
	if !strings.Contains(agentSystem, "唯一工具是 read_stock") || !strings.Contains(answerInput, "KB-100.Available=8") || !strings.Contains(answerInput, "2026-12-14 10:00") {
		t.Fatalf("specialist did not receive bounded tools and verified facts: system=%q input=%q", agentSystem, answerInput)
	}
	if len(turn.Handoff.AllowedActions) != 1 || turn.Handoff.AllowedActions[0] != "read_stock" {
		t.Fatalf("unexpected allowed actions: %#v", turn.Handoff.AllowedActions)
	}
}

func TestHandleWithAgentsRejectsUnauthorizedOrderToolBeforeReadingOrder(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request chatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		if calls.Add(1) == 1 {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"intent\":\"order\"}"}}]}`))
		} else {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"action\":\"read_owned_order\",\"order_id\":\"O-1001\"}"}}]}`))
		}
	}))
	defer server.Close()
	id := Customer("s-other")
	id.UserID = "u-2"
	turn, err := HandleWithAgents(context.Background(), id, "订单 O-1001 到哪了", ModelClient{BaseURL: server.URL, Model: "test", HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 || !turn.NeedsHuman || turn.FailureCode != "facts_blocked" || turn.Draft != "" {
		t.Fatalf("unauthorized order reached answer generation: calls=%d turn=%#v", calls.Load(), turn)
	}
}

func TestHandleWithAgentsLimitsComplaintToHumanReview(t *testing.T) {
	var calls atomic.Int32
	var system string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request chatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch calls.Add(1) {
		case 1:
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"intent\":\"complaint\"}"}}]}`))
		case 2:
			system = request.Messages[0].Content
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"action\":\"request_human_review\"}"}}]}`))
		default:
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"action\":\"answer\",\"text\":\"已登记，转人工复核。\"}"}}]}`))
		}
	}))
	defer server.Close()
	turn, err := HandleWithAgents(context.Background(), Customer("s-complaint"), "我要投诉并申请赔偿", ModelClient{BaseURL: server.URL, Model: "test", HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 3 || turn.NeedsHuman || len(turn.Handoff.AllowedActions) != 1 || turn.Handoff.AllowedActions[0] != "request_human_review" || !strings.Contains(system, "不得承诺退款或赔偿") {
		t.Fatalf("complaint guard failed: %#v system=%q", turn, system)
	}
}

func TestHandleWithAgentsRejectsToolNotAllowedBySpecialist(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if calls.Add(1) == 1 {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"intent\":\"stock\"}"}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"action\":\"read_owned_order\",\"order_id\":\"O-1001\"}"}}]}`))
	}))
	defer server.Close()
	turn, err := HandleWithAgents(context.Background(), Customer("s-1"), "KB-100 还有货吗", ModelClient{BaseURL: server.URL, Model: "test", HTTPClient: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 || !turn.NeedsHuman || turn.FailureCode != "tool_not_allowed_or_repeated" {
		t.Fatalf("unlisted tool was not rejected: calls=%d turn=%#v", calls.Load(), turn)
	}
}

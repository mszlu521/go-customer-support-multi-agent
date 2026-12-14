package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClassifyWithModelUsesOpenAICompatibleRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("request target: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer local-test-key" {
			t.Fatalf("authorization header: %q", r.Header.Get("Authorization"))
		}
		var request chatRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatal(err)
		}
		if request.Model != "test-model" || len(request.Messages) != 2 || request.Messages[1].Content != "键盘还有现货吗" {
			t.Fatalf("request body: %#v", request)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"intent\":\"stock\"}"}}]}`))
	}))
	defer server.Close()

	got, err := ClassifyWithModel(context.Background(), ModelClient{
		BaseURL: server.URL + "/v1", APIKey: "local-test-key", Model: "test-model", HTTPClient: server.Client(),
	}, "键盘还有现货吗")
	if err != nil || got != IntentStock {
		t.Fatalf("ClassifyWithModel() = %q, %v", got, err)
	}
}

func TestClassifyWithModelRejectsInvalidModelOutput(t *testing.T) {
	for _, output := range []string{`{"intent":"refund_everyone"}`, `{"intent":"stock","actions":["refund"]}`, `{"intent":"order"} extra`} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			encoded, _ := json.Marshal(output)
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":` + string(encoded) + `}}]}`))
		}))
		_, err := ClassifyWithModel(context.Background(), ModelClient{BaseURL: server.URL, Model: "test", HTTPClient: server.Client()}, "订单")
		server.Close()
		if err == nil {
			t.Fatalf("accepted model output %q", output)
		}
	}
}

func TestModelClientReportsHTTPAndTimeoutFailures(t *testing.T) {
	unavailable := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "private provider detail", http.StatusServiceUnavailable)
	}))
	_, err := (ModelClient{BaseURL: unavailable.URL, Model: "test", HTTPClient: unavailable.Client()}).Complete(context.Background(), "system", "question")
	unavailable.Close()
	if err == nil || !strings.Contains(err.Error(), "503") || strings.Contains(err.Error(), "private provider detail") {
		t.Fatalf("unexpected HTTP error: %v", err)
	}

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(30 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"late"}}]}`))
	}))
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err = (ModelClient{BaseURL: slow.URL, Model: "test", HTTPClient: slow.Client()}).Complete(ctx, "system", "question")
	slow.Close()
	if err == nil {
		t.Fatal("expected request cancellation")
	}
}

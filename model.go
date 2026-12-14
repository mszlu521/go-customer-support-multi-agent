package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const maxModelResponseBytes = 1 << 20

// ModelClient talks to a chat-completions endpoint that follows the OpenAI request shape.
type ModelClient struct {
	BaseURL    string
	APIKey     string
	Model      string
	HTTPClient *http.Client
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

func (c ModelClient) Complete(ctx context.Context, system, user string) (string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(c.BaseURL), "/")
	if baseURL == "" || strings.TrimSpace(c.Model) == "" {
		return "", errors.New("model_configuration_required")
	}
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	payload, err := json.Marshal(chatRequest{Model: c.Model, Messages: []chatMessage{{Role: "system", Content: system}, {Role: "user", Content: user}}})
	if err != nil {
		return "", fmt.Errorf("encode_model_request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("build_model_request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("model_request_failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("model_http_status: %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxModelResponseBytes+1))
	if err != nil {
		return "", fmt.Errorf("read_model_response: %w", err)
	}
	if len(body) > maxModelResponseBytes {
		return "", errors.New("model_response_too_large")
	}
	var decoded chatResponse
	if err := json.Unmarshal(body, &decoded); err != nil {
		return "", fmt.Errorf("decode_model_response: %w", err)
	}
	if len(decoded.Choices) != 1 || strings.TrimSpace(decoded.Choices[0].Message.Content) == "" {
		return "", errors.New("model_response_missing_content")
	}
	return strings.TrimSpace(decoded.Choices[0].Message.Content), nil
}

type intentOutput struct {
	Intent Intent `json:"intent"`
}

func ClassifyWithModel(ctx context.Context, client ModelClient, text string) (Intent, error) {
	if strings.TrimSpace(text) == "" {
		return IntentUnknown, errors.New("question_required")
	}
	content, err := client.Complete(ctx,
		"把顾客问题分到 product、stock、order、complaint、unknown 五类。只返回 JSON，例如 {\"intent\":\"stock\"}。不要输出解释。",
		text,
	)
	if err != nil {
		return IntentUnknown, err
	}
	var result intentOutput
	decoder := json.NewDecoder(strings.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&result); err != nil {
		return IntentUnknown, fmt.Errorf("invalid_intent_output: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return IntentUnknown, errors.New("invalid_intent_output: trailing content")
	}
	switch result.Intent {
	case IntentProduct, IntentStock, IntentOrder, IntentComplaint, IntentUnknown:
		return result.Intent, nil
	default:
		return IntentUnknown, errors.New("invalid_intent_output: unsupported intent")
	}
}

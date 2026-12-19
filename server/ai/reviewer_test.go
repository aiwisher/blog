package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMockReview(t *testing.T) {
	cases := []struct {
		name         string
		content      string
		wantDecision Decision
	}{
		{name: "正常评论", content: "写得很清楚，学到了很多", wantDecision: DecisionPass},
		{name: "存疑推广", content: "这是广告推广内容", wantDecision: DecisionDoubt},
		{name: "驳回引流", content: "想赚钱就加微信详聊", wantDecision: DecisionReject},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := mockReview(tc.content)
			if result.Decision != tc.wantDecision {
				t.Fatalf("decision = %d, want %d", result.Decision, tc.wantDecision)
			}
			if result.Model != "mock" {
				t.Fatalf("model = %q, want mock", result.Model)
			}
			if result.Reason == "" {
				t.Fatal("all results should carry reason")
			}
		})
	}
}

func TestParseReviewContent(t *testing.T) {
	content := "```json\n{\"decision\":\"REJECT\",\"reason\":\"包含广告\"}\n```"
	result, err := parseReviewContent(content)
	if err != nil {
		t.Fatalf("parseReviewContent error: %v", err)
	}
	if result.Decision != DecisionReject {
		t.Fatalf("decision = %d, want reject", result.Decision)
	}
	if result.Reason != "包含广告" {
		t.Fatalf("reason = %q", result.Reason)
	}

	pass, err := parseReviewContent(`{"decision":"pass","reason":""}`)
	if err != nil {
		t.Fatalf("parse pass error: %v", err)
	}
	if pass.Decision != DecisionPass || pass.Reason == "" {
		t.Fatalf("pass without reason should get default reason: %+v", pass)
	}

	doubt, err := parseReviewContent(`{"decision":"doubt","reason":""}`)
	if err != nil {
		t.Fatalf("parse doubt error: %v", err)
	}
	if doubt.Decision != DecisionDoubt || doubt.Reason == "" {
		t.Fatalf("doubt without reason should get default reason: %+v", doubt)
	}

	if _, err := parseReviewContent(`{"decision":"unknown","reason":"x"}`); err == nil {
		t.Fatal("expected error for invalid decision")
	}
	if _, err := parseReviewContent("not json"); err == nil {
		t.Fatal("expected error for invalid json")
	}
}

func TestDeepSeekReview(t *testing.T) {
	var gotAuth string
	var gotPath string
	var gotReq chatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotReq)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices":[{"message":{"content":"{\"decision\":\"doubt\",\"reason\":\"疑似广告\"}"}}],
			"usage":{"prompt_tokens":120,"completion_tokens":20}
		}`))
	}))
	defer server.Close()

	settings := Settings{
		APIKey:       "test-key",
		BaseURL:      server.URL,
		Model:        "deepseek-chat",
		Timeout:      2 * time.Second,
		ReviewPrompt: DefaultReviewPrompt,
	}
	result, err := deepseekReview(context.Background(), settings, "文章标题", "这是推广内容")
	if err != nil {
		t.Fatalf("deepseekReview error: %v", err)
	}
	if gotPath != "/chat/completions" {
		t.Fatalf("path = %q, want /chat/completions", gotPath)
	}
	if gotAuth != "Bearer test-key" {
		t.Fatalf("authorization = %q", gotAuth)
	}
	if gotReq.Model != "deepseek-chat" || gotReq.ResponseFormat == nil || gotReq.ResponseFormat.Type != "json_object" {
		t.Fatalf("unexpected request: %+v", gotReq)
	}
	if len(gotReq.Messages) != 2 || !strings.Contains(gotReq.Messages[1].Content, "这是推广内容") {
		t.Fatalf("unexpected messages: %+v", gotReq.Messages)
	}
	if result.Decision != DecisionDoubt || result.Reason != "疑似广告" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.PromptTokens != 120 || result.CompletionTokens != 20 {
		t.Fatalf("unexpected usage: %+v", result)
	}
	if result.Model != "deepseek-chat" {
		t.Fatalf("model = %q", result.Model)
	}
}

func TestDeepSeekReviewHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"message":"service unavailable"}}`))
	}))
	defer server.Close()

	settings := Settings{APIKey: "k", BaseURL: server.URL, Model: "m", Timeout: time.Second, ReviewPrompt: DefaultReviewPrompt}
	if _, err := deepseekReview(context.Background(), settings, "t", "c"); err == nil {
		t.Fatal("expected http error")
	}
}

func TestUseMock(t *testing.T) {
	if !(Settings{}).UseMock() {
		t.Fatal("empty api key should use mock")
	}
	if !(Settings{APIKey: "key", Mock: true}).UseMock() {
		t.Fatal("explicit mock should use mock")
	}
	if (Settings{APIKey: "key"}).UseMock() {
		t.Fatal("api key without mock should use deepseek")
	}
}

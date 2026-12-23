package comment

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"blog/helper"
)

type testChatRequest struct {
	Model          string `json:"model"`
	ResponseFormat *struct {
		Type string `json:"type"`
	} `json:"response_format"`
	Messages []helper.DeepSeekMessage `json:"messages"`
}

func TestDeepSeekReview(t *testing.T) {
	var gotAuth string
	var gotPath string
	var gotReq testChatRequest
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

	settings := AIReviewSettings{
		DeepSeek: helper.DeepSeekConfig{
			APIKey:  "test-key",
			BaseURL: server.URL,
			Model:   "deepseek-chat",
			Timeout: 2 * time.Second,
		},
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

	settings := AIReviewSettings{
		DeepSeek:     helper.DeepSeekConfig{APIKey: "k", BaseURL: server.URL, Model: "m", Timeout: time.Second},
		ReviewPrompt: DefaultReviewPrompt,
	}
	if _, err := deepseekReview(context.Background(), settings, "t", "c"); err == nil {
		t.Fatal("expected http error")
	}
}

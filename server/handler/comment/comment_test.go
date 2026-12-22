package comment

import (
	"testing"
	"time"
)

func TestSanitizeCommentContent(t *testing.T) {
	input := "你好\x00\u200b世界\r\n\t第二行\u202e结束"
	want := "你好世界\n\t第二行结束"
	if got := sanitizeCommentContent(input); got != want {
		t.Fatalf("sanitize = %q, want %q", got, want)
	}
	if got := sanitizeCommentContent("第一行\n\n\n\n第二行"); got != "第一行\n\n第二行" {
		t.Fatalf("collapse newlines = %q", got)
	}
	if got := sanitizeCommentContent("加\u200b微信"); got != "加微信" {
		t.Fatalf("zero width should be removed, got %q", got)
	}
}

func TestIPRateLimiter(t *testing.T) {
	limiter := &ipRateLimiter{hits: make(map[string][]time.Time)}
	now := time.Now()
	for i := 0; i < commentIPMax; i++ {
		if !limiter.Allow("1.2.3.4", now) {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if limiter.Allow("1.2.3.4", now) {
		t.Fatal("request over limit should be rejected")
	}
	if !limiter.Allow("5.6.7.8", now) {
		t.Fatal("other ip should be allowed")
	}
	if !limiter.Allow("1.2.3.4", now.Add(commentIPWindow+time.Second)) {
		t.Fatal("request after window should be allowed")
	}
}

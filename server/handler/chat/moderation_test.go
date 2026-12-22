package chat

import "testing"

func TestModerateContent(t *testing.T) {
	blocked := []string{
		"这里有人赌博吗",
		"加 微 信 领 取",
		"兼职日结高薪",
		"免费领取优惠",
		"网址：ｗｗｗ．加微信",
	}
	for _, content := range blocked {
		if result := ModerateContent(content); !result.Blocked {
			t.Fatalf("expected blocked for %q", content)
		}
	}

	allowed := []string{
		"大家好，今天天气不错",
		"Go 的 goroutine 很轻量",
		"<script>alert(1)</script> 只是普通文本",
	}
	for _, content := range allowed {
		if result := ModerateContent(content); result.Blocked {
			t.Fatalf("expected allowed for %q, got %s", content, result.Reason)
		}
	}
}

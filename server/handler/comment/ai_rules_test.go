package comment

import (
	"strings"
	"testing"
)

func TestPrecheckComment(t *testing.T) {
	cases := []struct {
		name  string
		input string
		hit   bool
	}{
		{name: "正常评论", input: "写得很清楚，学到了很多，期待下一篇", hit: false},
		{name: "包含链接", input: "参考资料见 https://example.com/a", hit: true},
		{name: "包含手机号", input: "有事联系我 13800138000", hit: true},
		{name: "包含微信号", input: "可以加我微信聊", hit: true},
		{name: "零宽字符绕过", input: "加\u200b微\u200b信详聊", hit: true},
		{name: "全角字符绕过", input: "加Ｖ信详聊", hit: true},
		{name: "广告敏感词", input: "这是广告推广内容", hit: true},
		{name: "脚本片段", input: "试试 <script>alert(1)</script>", hit: true},
		{name: "大量重复字符", input: strings.Repeat("a", 30), hit: true},
		{name: "重复字符占比过高", input: strings.Repeat("哈", 12) + "你好呀朋友今天天气不错", hit: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hit, reason := PrecheckComment(tc.input)
			if hit != tc.hit {
				t.Fatalf("hit = %v, want %v (reason=%q)", hit, tc.hit, reason)
			}
			if hit && reason == "" {
				t.Fatal("rule hit should carry reason")
			}
		})
	}
}

package chat

import "strings"

var moderationReplacer = strings.NewReplacer(
	" ", "", "\t", "", "\n", "", "\r", "",
	".", "", "·", "", "-", "", "_", "", "*", "", "/", "", "\\", "", "|", "",
	"\u200b", "", "\u200c", "", "\u200d", "", "\u200e", "", "\u200f", "", "\ufeff", "",
)

// ModerationResult 是本地敏感词检测结果。
type ModerationResult struct {
	Blocked bool
	Reason  string
}

// ModerateContent 对消息内容做本地敏感词检测，敏感词列表从 config 表 chat.sensitive_words 读取。
// 先做小写化与去空白/分隔符/零宽字符归一化，避免简单加空格绕过。
func ModerateContent(content string) ModerationResult {
	if strings.TrimSpace(content) == "" {
		return ModerationResult{}
	}
	normalized := normalizeForModeration(content)
	if normalized == "" {
		return ModerationResult{}
	}
	for _, word := range LoadSettings().SensitiveWords {
		needle := normalizeForModeration(word)
		if needle != "" && strings.Contains(normalized, needle) {
			return ModerationResult{
				Blocked: true,
				Reason:  "命中本地敏感词规则，已拦截",
			}
		}
	}
	return ModerationResult{}
}

func normalizeForModeration(content string) string {
	var builder strings.Builder
	for _, r := range strings.ToLower(content) {
		if r >= 0xFF01 && r <= 0xFF5E {
			r -= 0xFEE0
		} else if r == 0x3000 {
			r = ' '
		}
		builder.WriteRune(r)
	}
	return moderationReplacer.Replace(builder.String())
}

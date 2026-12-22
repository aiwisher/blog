package chat

import "strings"

// sensitiveWords 是本地敏感词兜底列表，覆盖违法与不良信息底线。
// 该列表不能替代第三方内容安全服务与人工复核，上线前需接入专业审核能力。
var sensitiveWords = []string{
	"赌博", "博彩", "网赌", "六合彩", "私彩",
	"色情", "裸聊", "约炮", "招嫖", "卖淫", "嫖娼",
	"毒品", "冰毒", "海洛因", "大麻", "制毒", "吸毒",
	"枪支", "弹药", "炸药", "恐怖袭击", "暴恐", "爆炸物",
	"自杀教程", "雇凶", "绑架", "拐卖",
	"代开发票", "办假证", "刷单", "返利", "兼职日结", "高薪日结",
	"点击领取", "免费领取", "贷款秒批", "裸贷", "套路贷",
	"人肉搜索", "开盒", "网暴", "辱骂", "恐吓",
	"加微信", "加qq", "加vx", "微信号", "qq群", "私聊引流",
}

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

// ModerateContent 对消息内容做本地敏感词检测。
// 先做小写化与去空白/分隔符/零宽字符归一化，避免简单加空格绕过。
func ModerateContent(content string) ModerationResult {
	if strings.TrimSpace(content) == "" {
		return ModerationResult{}
	}
	normalized := normalizeForModeration(content)
	if normalized == "" {
		return ModerationResult{}
	}
	for _, word := range sensitiveWords {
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

package ai

import (
	"regexp"
	"strings"
)

var (
	ruleURL     = regexp.MustCompile(`(?i)(https?://|www\.)`)
	ruleContact = regexp.MustCompile(`(加[^，。,.!?！？]{0,3}微信|加v|vx|wx号|微信号|qq号|qq群|加我好友|私聊|联系方式|电话联系)`)
	rulePhone   = regexp.MustCompile(`1[3-9][0-9]{9}`)
	ruleAd      = regexp.MustCompile(`(广告|推广|优惠券|返利|兼职|刷单|代考|赌博|博彩|色情|裸聊|贷款|免费领取|点击领取|代写)`)
	ruleScript  = regexp.MustCompile(`(?i)(<script|javascript:|on[a-z]+\s*=|document\.cookie|eval\()`)
)

// PrecheckComment 在调用 AI 之前做本地确定性规则预检。
// 命中任一规则时直接返回 true 和转人工理由，不调用 AI，避免提示词注入绕过审核和浪费 token。
func PrecheckComment(content string) (bool, string) {
	if strings.TrimSpace(content) == "" {
		return false, ""
	}
	normalized := normalizeForRuleCheck(content)
	// 去掉空白与常见分隔符，防止“加 微 信”“加.微.信”这类绕过。
	compact := strings.NewReplacer(
		" ", "", "\t", "", "\n", "", ".", "", "·", "", "-", "", "_", "", "*", "", "/", "", "\\", "",
	).Replace(normalized)

	switch {
	case ruleScript.MatchString(normalized):
		return true, "本地规则命中：疑似包含脚本或恶意代码片段，需人工复核"
	case ruleURL.MatchString(normalized):
		return true, "本地规则命中：包含外部链接，需人工复核"
	case rulePhone.MatchString(compact):
		return true, "本地规则命中：疑似包含手机号，需人工复核"
	case ruleContact.MatchString(compact):
		return true, "本地规则命中：疑似包含联系方式或引流内容，需人工复核"
	case ruleAd.MatchString(compact):
		return true, "本地规则命中：疑似包含广告推广或敏感词，需人工复核"
	}
	if hit, reason := checkRepeatRunes(content); hit {
		return true, reason
	}
	return false, ""
}

func normalizeForRuleCheck(content string) string {
	var b strings.Builder
	b.Grow(len(content))
	for _, r := range content {
		if isInvisibleRune(r) {
			continue
		}
		// 常见全角字符折叠为半角，防止全角数字/字母绕过匹配。
		if r >= 0xFF01 && r <= 0xFF5E {
			r -= 0xFEE0
		} else if r == 0x3000 {
			r = ' '
		}
		b.WriteRune(r)
	}
	return strings.ToLower(b.String())
}

func isInvisibleRune(r rune) bool {
	switch {
	case r >= 0x200B && r <= 0x200F: // 零宽空格、零宽连接符、方向标记
		return true
	case r >= 0x202A && r <= 0x202E: // 双向文本控制
		return true
	case r >= 0x2060 && r <= 0x206F: // 不可见格式字符
		return true
	case r == 0xFEFF || r == 0x00AD: // BOM、软连字符
		return true
	}
	return false
}

func checkRepeatRunes(content string) (bool, string) {
	runes := []rune(content)
	if len(runes) == 0 {
		return false, ""
	}
	maxRun := 0
	run := 0
	var prev rune
	freq := make(map[rune]int, 32)
	maxFreq := 0
	for i, r := range runes {
		freq[r]++
		if freq[r] > maxFreq {
			maxFreq = freq[r]
		}
		if i > 0 && r == prev {
			run++
		} else {
			run = 1
		}
		if run > maxRun {
			maxRun = run
		}
		prev = r
	}
	if maxRun >= 15 {
		return true, "本地规则命中：包含大量连续重复字符，疑似刷屏内容，需人工复核"
	}
	if len(runes) >= 20 && maxFreq*5 >= len(runes)*2 {
		return true, "本地规则命中：重复字符占比过高，疑似刷屏内容，需人工复核"
	}
	return false, ""
}

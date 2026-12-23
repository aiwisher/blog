package comment

import (
	"regexp"
	"strings"
)

func compileRule(pattern string, fallback *regexp.Regexp) *regexp.Regexp {
	if re, err := regexp.Compile(pattern); err == nil {
		return re
	}
	return fallback
}

var (
	fallbackRuleURL     = regexp.MustCompile(defaultRuleURLPattern)
	fallbackRuleContact = regexp.MustCompile(defaultRuleContactPattern)
	fallbackRulePhone   = regexp.MustCompile(defaultRulePhonePattern)
	fallbackRuleAd      = regexp.MustCompile(defaultRuleAdPattern)
	fallbackRuleScript  = regexp.MustCompile(defaultRuleScriptPattern)
)

// PrecheckComment 在调用 AI 之前做本地确定性规则预检。
// 命中任一规则时直接返回 true 和转人工理由，不调用 AI，避免提示词注入绕过审核和浪费 token。
func PrecheckComment(content string) (bool, string) {
	settings := LoadAIReviewSettings()
	if strings.TrimSpace(content) == "" {
		return false, ""
	}
	normalized := normalizeForRuleCheck(content)
	compact := strings.NewReplacer(
		" ", "", "\t", "", "\n", "", ".", "", "·", "", "-", "", "_", "", "*", "", "/", "", "\\", "",
	).Replace(normalized)

	ruleURL := compileRule(settings.RuleURLPattern, fallbackRuleURL)
	ruleContact := compileRule(settings.RuleContactPattern, fallbackRuleContact)
	rulePhone := compileRule(settings.RulePhonePattern, fallbackRulePhone)
	ruleAd := compileRule(settings.RuleAdPattern, fallbackRuleAd)
	ruleScript := compileRule(settings.RuleScriptPattern, fallbackRuleScript)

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
	if hit, reason := checkRepeatRunes(content, settings); hit {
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
	case r >= 0x200B && r <= 0x200F:
		return true
	case r >= 0x202A && r <= 0x202E:
		return true
	case r >= 0x2060 && r <= 0x206F:
		return true
	case r == 0xFEFF || r == 0x00AD:
		return true
	}
	return false
}

func checkRepeatRunes(content string, settings AIReviewSettings) (bool, string) {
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
	if maxRun >= settings.RuleMaxRepeatRun {
		return true, "本地规则命中：包含大量连续重复字符，疑似刷屏内容，需人工复核"
	}
	if len(runes) >= settings.RuleRepeatMinLength && maxFreq*100 >= len(runes)*settings.RuleRepeatRatioPercent {
		return true, "本地规则命中：重复字符占比过高，疑似刷屏内容，需人工复核"
	}
	return false, ""
}

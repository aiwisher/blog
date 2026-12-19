package admin

import (
	"blog/helper"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mojocn/base64Captcha"
)

const (
	// 图形验证码 2 分钟内有效，最多尝试 5 次。
	captchaTTL      = 2 * time.Minute
	captchaMaxTries = 5
	// 剔除 0/O/1/l/I 等易混淆字符。
	captchaSource = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789"
)

type captchaEntry struct {
	answer    string
	expiresAt time.Time
	attempts  int
}

// 图形验证码答案保存在进程内存中，重启后失效；单实例部署足够，多实例可换成 Redis。
var captchaStore = struct {
	sync.Mutex
	entries map[string]*captchaEntry
}{entries: make(map[string]*captchaEntry)}

var captchaDriver = base64Captcha.NewDriverString(
	48, 130,
	6,
	base64Captcha.OptionShowHollowLine|base64Captcha.OptionShowSineLine,
	4,
	captchaSource,
	nil, nil, nil,
)

// captchaManagement 是图形验证码接口的处理器集合。
type captchaManagement struct{}

// CaptchaManagement 是导出的单例，供 router 注册路由时引用。
var CaptchaManagement captchaManagement

func init() {
	CaptchaManagement = captchaManagement{}
}

// GetCaptcha 生成一张 4 位带干扰线噪点的图形验证码，返回验证码 ID 和 base64 图片。
// 请求示例：GET /captcha
func (r captchaManagement) GetCaptcha(c *gin.Context) {
	id, question, answer := captchaDriver.GenerateIdQuestionAnswer()
	item, err := captchaDriver.DrawCaptcha(question)
	if err != nil {
		helper.Error(c, 1, "验证码生成失败，请稍后重试")
		return
	}

	now := time.Now()
	captchaStore.Lock()
	for k, v := range captchaStore.entries {
		if now.After(v.expiresAt) {
			delete(captchaStore.entries, k)
		}
	}
	captchaStore.entries[id] = &captchaEntry{
		answer:    strings.ToLower(answer),
		expiresAt: now.Add(captchaTTL),
	}
	captchaStore.Unlock()

	helper.Success(c, gin.H{
		"captcha_id":         id,
		"image":              item.EncodeB64string(),
		"expires_in_seconds": int(captchaTTL.Seconds()),
	}, "")
}

// verifyCaptcha 校验并消费图形验证码：通过返回空串，失败返回给用户看的错误提示。
// 忽略大小写，验证通过后立即删除，保证一次性使用。
func verifyCaptcha(id, code string) string {
	captchaStore.Lock()
	defer captchaStore.Unlock()

	entry, ok := captchaStore.entries[id]
	if !ok {
		return "请先获取图形验证码"
	}
	if time.Now().After(entry.expiresAt) {
		delete(captchaStore.entries, id)
		return "验证码已过期，请刷新后重试"
	}
	if entry.attempts >= captchaMaxTries {
		delete(captchaStore.entries, id)
		return "验证码错误次数过多，请刷新后重试"
	}
	if strings.ToLower(strings.TrimSpace(code)) != entry.answer {
		entry.attempts++
		return "验证码错误"
	}
	delete(captchaStore.entries, id)
	return ""
}

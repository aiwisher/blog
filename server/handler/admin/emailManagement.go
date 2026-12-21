package admin

import (
	"blog/config"
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	// 邮箱验证码 2 分钟内有效。
	emailCodeTTL         = 2 * time.Minute
	emailCodeCooldown    = 60 * time.Second
	emailCodeMaxAttempts = 5
)

// 邮箱验证码按用途隔离存储，避免注册验证码被用于重置密码等其他流程。
const (
	emailPurposeRegister = "register"
	emailPurposeReset    = "reset"
	emailPurposeChange   = "change_email"
)

type emailCodeEntry struct {
	code       string
	expiresAt  time.Time
	lastSentAt time.Time
	attempts   int
}

// 邮箱验证码保存在进程内存中，重启后失效；单实例部署足够，多实例可换成 Redis。
var emailCodeStore = struct {
	sync.Mutex
	entries map[string]*emailCodeEntry
}{entries: make(map[string]*emailCodeEntry)}

func emailCodeKey(purpose, email string) string {
	return purpose + "|" + email
}

// emailManagement 是邮箱验证码发送接口的处理器集合。
type emailManagement struct{}

// EmailManagement 是导出的单例，供 router 注册路由时引用。
var EmailManagement emailManagement

func init() {
	EmailManagement = emailManagement{}
}

// SendEmailCodeReq 是发送邮箱验证码的请求体，必须先通过图形验证码的人机校验。
type SendEmailCodeReq struct {
	Email       string `json:"email" binding:"required"`
	CaptchaID   string `json:"captcha_id" binding:"required"`
	CaptchaCode string `json:"captcha_code" binding:"required"`
}

// SendEmailCodeResp 是发送成功后的响应，开发模式下会返回 dev_code 方便本地联调。
type SendEmailCodeResp struct {
	ExpiresInSeconds int    `json:"expires_in_seconds"`
	DevCode          string `json:"dev_code,omitempty"`
}

// reserveEmailCode 检查冷却并生成、暂存验证码；失败返回给用户看的错误提示。
func reserveEmailCode(purpose, email string, now time.Time) (string, string) {
	key := emailCodeKey(purpose, email)
	emailCodeStore.Lock()
	defer emailCodeStore.Unlock()
	if len(emailCodeStore.entries) > 4096 {
		for k, v := range emailCodeStore.entries {
			if now.After(v.expiresAt) {
				delete(emailCodeStore.entries, k)
			}
		}
	}
	if entry, ok := emailCodeStore.entries[key]; ok {
		if wait := emailCodeCooldown - now.Sub(entry.lastSentAt); wait > 0 {
			seconds := int(wait.Seconds()) + 1
			return "", fmt.Sprintf("验证码发送过于频繁，请 %d 秒后再试", seconds)
		}
	}
	code, err := generateEmailCode()
	if err != nil {
		return "", "验证码发送失败，请稍后重试"
	}
	// 先占位保证 60 秒内不能重复发送，发送失败时再回滚。
	emailCodeStore.entries[key] = &emailCodeEntry{
		code:       code,
		expiresAt:  now.Add(emailCodeTTL),
		lastSentAt: now,
	}
	return code, ""
}

func discardEmailCode(purpose, email string) {
	emailCodeStore.Lock()
	delete(emailCodeStore.entries, emailCodeKey(purpose, email))
	emailCodeStore.Unlock()
}

func emailCodeSubjectBody(purpose, code string) (string, string) {
	minutes := int(emailCodeTTL.Minutes())
	switch purpose {
	case emailPurposeReset:
		return "【我的博客】找回密码验证码",
			fmt.Sprintf("你的找回密码验证码是：%s，%d 分钟内有效。如非本人操作，请忽略此邮件。", code, minutes)
	case emailPurposeChange:
		return "【我的博客】换绑邮箱验证码",
			fmt.Sprintf("你的换绑邮箱验证码是：%s，%d 分钟内有效。如非本人操作，请忽略此邮件。", code, minutes)
	default:
		return "【我的博客】注册验证码",
			fmt.Sprintf("你的注册验证码是：%s，%d 分钟内有效。如非本人操作，请忽略此邮件。", code, minutes)
	}
}

// deliverEmailCode 发送或模拟发送验证码并生成响应；deliver=false 时不真正发信（防枚举占位用）。
func deliverEmailCode(purpose, email, code string, deliver bool) (SendEmailCodeResp, string) {
	resp := SendEmailCodeResp{ExpiresInSeconds: int(emailCodeTTL.Seconds())}
	cfg := config.GetEmailConfig()
	if cfg.DevMode {
		resp.DevCode = code
	}
	if !deliver {
		return resp, ""
	}
	if cfg.DevMode {
		log.Printf("【模拟邮件】邮箱 %s 的验证码：%s（%d 分钟内有效）", email, code, int(emailCodeTTL.Minutes()))
		return resp, ""
	}
	subject, body := emailCodeSubjectBody(purpose, code)
	if err := sendVerificationEmail(cfg, email, subject, body); err != nil {
		discardEmailCode(purpose, email)
		log.Printf("发送邮箱验证码失败(%s): %v", email, err)
		return SendEmailCodeResp{}, "验证码发送失败，请稍后重试"
	}
	return resp, ""
}

// SendEmailCode 在图形验证码校验通过后向邮箱发送注册验证码。
// 请求示例：POST /send_email_code {"email":"a@b.com","captcha_id":"...","captcha_code":"Ab3d"}
func (r emailManagement) SendEmailCode(c *gin.Context) {
	var req SendEmailCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "请输入邮箱地址和图形验证码")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmail(email) {
		helper.Error(c, 1, "请输入正确的邮箱地址")
		return
	}
	captchaCode := strings.TrimSpace(req.CaptchaCode)
	if msg := verifyCaptcha(strings.TrimSpace(req.CaptchaID), captchaCode); msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	// 查询邮箱是否已被绑定：已绑定邮箱同样生成占位验证码并返回相同成功响应，
	// 只是不真正发送，避免攻击者通过接口提示枚举已注册邮箱。
	var bound int64
	if err := dao.Db.Model(&model.User{}).Where("email = ?", email).Count(&bound).Error; err != nil {
		helper.Error(c, 1, "验证码发送失败，请稍后重试")
		return
	}

	code, errMsg := reserveEmailCode(emailPurposeRegister, email, time.Now())
	if errMsg != "" {
		helper.Error(c, 1, errMsg)
		return
	}
	resp, errMsg := deliverEmailCode(emailPurposeRegister, email, code, bound == 0)
	if errMsg != "" {
		helper.Error(c, 1, errMsg)
		return
	}
	helper.Success(c, resp, "验证码已发送")
}

// SendResetPasswordCode 在图形验证码校验通过后向已绑定邮箱发送找回密码验证码；
// 未注册邮箱同样返回成功响应，避免通过接口枚举已注册邮箱。
// 请求示例：POST /send_reset_password_code {"email":"a@b.com","captcha_id":"...","captcha_code":"Ab3d"}
func (r emailManagement) SendResetPasswordCode(c *gin.Context) {
	var req SendEmailCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "请输入邮箱地址和图形验证码")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmail(email) {
		helper.Error(c, 1, "请输入正确的邮箱地址")
		return
	}
	captchaCode := strings.TrimSpace(req.CaptchaCode)
	if msg := verifyCaptcha(strings.TrimSpace(req.CaptchaID), captchaCode); msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	var bound int64
	if err := dao.Db.Model(&model.User{}).Where("email = ?", email).Count(&bound).Error; err != nil {
		helper.Error(c, 1, "验证码发送失败，请稍后重试")
		return
	}
	code, errMsg := reserveEmailCode(emailPurposeReset, email, time.Now())
	if errMsg != "" {
		helper.Error(c, 1, errMsg)
		return
	}
	resp, errMsg := deliverEmailCode(emailPurposeReset, email, code, bound > 0)
	if errMsg != "" {
		helper.Error(c, 1, errMsg)
		return
	}
	helper.Success(c, resp, "验证码已发送")
}

// VerifyEmailCodeReq 是校验邮箱验证码的请求体。
type VerifyEmailCodeReq struct {
	Email     string `json:"email" binding:"required"`
	EmailCode string `json:"email_code" binding:"required"`
}

// VerifyEmailCode 校验注册邮箱验证码是否正确，不消费验证码，方便前端在提交前单独校验。
// 请求示例：POST /verify_email_code {"email":"a@b.com","email_code":"123456"}
func (r emailManagement) VerifyEmailCode(c *gin.Context) {
	var req VerifyEmailCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "请输入邮箱地址和邮箱验证码")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmail(email) {
		helper.Error(c, 1, "请输入正确的邮箱地址")
		return
	}
	emailCode := strings.TrimSpace(req.EmailCode)
	if emailCode == "" {
		helper.Error(c, 1, "请输入邮箱验证码")
		return
	}
	if msg := checkEmailCode(emailPurposeRegister, email, emailCode, false); msg != "" {
		helper.Error(c, 1, msg)
		return
	}
	helper.Success(c, gin.H{"email": email, "verified": true}, "邮箱验证码校验通过")
}

// verifyEmailCode 校验并消费注册邮箱验证码：通过返回空串，失败返回给用户看的错误提示。
func verifyEmailCode(email, code string) string {
	return checkEmailCode(emailPurposeRegister, email, code, true)
}

// checkEmailCode 校验指定用途的邮箱验证码，consume 为 true 时校验通过后立即删除，保证只能使用一次。
func checkEmailCode(purpose, email, code string, consume bool) string {
	now := time.Now()
	key := emailCodeKey(purpose, email)
	emailCodeStore.Lock()
	defer emailCodeStore.Unlock()

	entry, ok := emailCodeStore.entries[key]
	if !ok {
		return "请先获取邮箱验证码"
	}
	if now.After(entry.expiresAt) {
		delete(emailCodeStore.entries, key)
		return "验证码已过期，请重新获取"
	}
	if entry.attempts >= emailCodeMaxAttempts {
		delete(emailCodeStore.entries, key)
		return "验证码错误次数过多，请重新获取"
	}
	if subtle.ConstantTimeCompare([]byte(entry.code), []byte(code)) != 1 {
		entry.attempts++
		return "验证码错误"
	}
	if consume {
		// 验证通过后立即删除，保证验证码只能用一次。
		delete(emailCodeStore.entries, key)
	}
	return ""
}

func generateEmailCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()+100000), nil
}

// sendVerificationEmail 通过 SMTP 发送验证码邮件，465 端口走 SSL/TLS，其他端口走 STARTTLS。
func sendVerificationEmail(cfg config.EmailConfig, to, subject, body string) error {
	if cfg.Host == "" || cfg.Username == "" || cfg.Password == "" || cfg.From == "" {
		return errors.New("SMTP 配置不完整")
	}

	message := buildEmailMessage(cfg.From, to, subject, body)
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	smtpAuth := smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host)

	if cfg.Port == 465 {
		conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: cfg.Host})
		if err != nil {
			return err
		}
		defer func(conn *tls.Conn) {
			err := conn.Close()
			if err != nil {

			}
		}(conn)
		client, err := smtp.NewClient(conn, cfg.Host)
		if err != nil {
			return err
		}
		defer func(client *smtp.Client) {
			err := client.Close()
			if err != nil {

			}
		}(client)
		if err := client.Auth(smtpAuth); err != nil {
			return err
		}
		if err := client.Mail(cfg.From); err != nil {
			return err
		}
		if err := client.Rcpt(to); err != nil {
			return err
		}
		writer, err := client.Data()
		if err != nil {
			return err
		}
		if _, err := writer.Write(message); err != nil {
			return err
		}
		if err := writer.Close(); err != nil {
			return err
		}
		return client.Quit()
	}

	return smtp.SendMail(addr, smtpAuth, cfg.From, []string{to}, message)
}

func buildEmailMessage(from, to, subject, body string) []byte {
	var b strings.Builder
	b.WriteString("From: " + from + "\r\n")
	b.WriteString("To: " + to + "\r\n")
	b.WriteString("Subject: =?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(subject)) + "?=\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(base64.StdEncoding.EncodeToString([]byte(body)))
	b.WriteString("\r\n")
	return []byte(b.String())
}

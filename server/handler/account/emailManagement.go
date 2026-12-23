package account

import (
	api "blog/api/account"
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

// 邮箱验证码按用途隔离存储，避免注册验证码被用于重置密码等其他流程。
const (
	emailPurposeRegister       = "register"
	emailPurposeReset          = "reset"
	emailPurposeChange         = "change_email"
	emailPurposeChangePassword = "change_password"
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

// reserveEmailCode 检查冷却并生成、暂存验证码；失败返回给用户看的错误提示。
func reserveEmailCode(purpose, email string, now time.Time) (string, string) {
	settings := LoadSettings()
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
		if wait := settings.EmailCodeCooldown - now.Sub(entry.lastSentAt); wait > 0 {
			seconds := int(wait.Seconds()) + 1
			return "", fmt.Sprintf("验证码发送过于频繁，请 %d 秒后再试", seconds)
		}
	}
	code, err := generateEmailCode()
	if err != nil {
		return "", "验证码发送失败，请稍后重试"
	}
	// 先占位保证冷却时间内不能重复发送，发送失败时再回滚。
	emailCodeStore.entries[key] = &emailCodeEntry{
		code:       code,
		expiresAt:  now.Add(settings.EmailCodeTTL),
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
	minutes := int(LoadSettings().EmailCodeTTL.Minutes())
	title := dao.ConfigString("site.title", "我的博客")
	switch purpose {
	case emailPurposeReset:
		return fmt.Sprintf("【%s】找回密码验证码", title),
			fmt.Sprintf("你的找回密码验证码是：%s，%d 分钟内有效。如非本人操作，请忽略此邮件。", code, minutes)
	case emailPurposeChange:
		return fmt.Sprintf("【%s】换绑邮箱验证码", title),
			fmt.Sprintf("你的换绑邮箱验证码是：%s，%d 分钟内有效。如非本人操作，请忽略此邮件。", code, minutes)
	case emailPurposeChangePassword:
		return fmt.Sprintf("【%s】修改密码验证码", title),
			fmt.Sprintf("你的修改密码验证码是：%s，%d 分钟内有效。如非本人操作，请忽略此邮件。", code, minutes)
	default:
		return fmt.Sprintf("【%s】注册验证码", title),
			fmt.Sprintf("你的注册验证码是：%s，%d 分钟内有效。如非本人操作，请忽略此邮件。", code, minutes)
	}
}

// deliverEmailCode 发送或模拟发送验证码；deliver=false 时不真正发信（防枚举占位用）。
func deliverEmailCode(purpose, email, code string, deliver bool) (int, string, string) {
	settings := LoadSettings()
	expiresIn := int(settings.EmailCodeTTL.Seconds())
	cfg := config.GetEmailConfig()
	devCode := ""
	if cfg.DevMode {
		devCode = code
	}
	if !deliver {
		return expiresIn, devCode, ""
	}
	if cfg.DevMode {
		log.Printf("【模拟邮件】邮箱 %s 的验证码：%s（%d 分钟内有效）", email, code, int(settings.EmailCodeTTL.Minutes()))
		return expiresIn, devCode, ""
	}
	subject, body := emailCodeSubjectBody(purpose, code)
	if err := sendVerificationEmail(cfg, email, subject, body); err != nil {
		discardEmailCode(purpose, email)
		log.Printf("发送邮箱验证码失败(%s): %v", email, err)
		return 0, "", "验证码发送失败，请稍后重试"
	}
	return expiresIn, devCode, ""
}

// SendEmailCode 向邮箱发送注册验证码。
// 请求示例：POST /send_email_code {"email":"a@b.com"}
func (handler) SendEmailCode(c *gin.Context) {
	var req api.SendEmailCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "请输入邮箱地址")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmail(email) {
		helper.Error(c, 1, "请输入正确的邮箱地址")
		return
	}

	// 查询邮箱是否已被绑定：已绑定邮箱同样生成占位验证码并返回相同成功响应，
	// 只是不真正发送，避免攻击者通过接口提示枚举已注册邮箱。
	emailHash := helper.HashEmail(email)
	var bound int64
	if err := dao.Db.Model(&model.User{}).Where("email_hash = ?", emailHash).Count(&bound).Error; err != nil {
		helper.Error(c, 1, "验证码发送失败，请稍后重试")
		return
	}

	code, errMsg := reserveEmailCode(emailPurposeRegister, email, time.Now())
	if errMsg != "" {
		helper.Error(c, 1, errMsg)
		return
	}
	expiresIn, devCode, errMsg := deliverEmailCode(emailPurposeRegister, email, code, bound == 0)
	if errMsg != "" {
		helper.Error(c, 1, errMsg)
		return
	}
	helper.Success(c, api.SendEmailCodeResp{ExpiresInSeconds: expiresIn, DevCode: devCode}, "验证码已发送")
}

// SendResetPasswordCode 向已绑定邮箱发送找回密码验证码；
// 未注册邮箱同样返回成功响应，避免通过接口枚举已注册邮箱。
// 请求示例：POST /send_reset_password_code {"email":"a@b.com"}
func (handler) SendResetPasswordCode(c *gin.Context) {
	var req api.SendResetPasswordCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "请输入邮箱地址")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmail(email) {
		helper.Error(c, 1, "请输入正确的邮箱地址")
		return
	}

	emailHash := helper.HashEmail(email)
	var bound int64
	if err := dao.Db.Model(&model.User{}).Where("email_hash = ?", emailHash).Count(&bound).Error; err != nil {
		helper.Error(c, 1, "验证码发送失败，请稍后重试")
		return
	}
	code, errMsg := reserveEmailCode(emailPurposeReset, email, time.Now())
	if errMsg != "" {
		helper.Error(c, 1, errMsg)
		return
	}
	expiresIn, devCode, errMsg := deliverEmailCode(emailPurposeReset, email, code, bound > 0)
	if errMsg != "" {
		helper.Error(c, 1, errMsg)
		return
	}
	helper.Success(c, api.SendResetPasswordCodeResp{ExpiresInSeconds: expiresIn, DevCode: devCode}, "验证码已发送")
}

// VerifyEmailCode 校验注册邮箱验证码是否正确，不消费验证码，方便前端在提交前单独校验。
// 请求示例：POST /verify_email_code {"email":"a@b.com","email_code":"123456"}
func (handler) VerifyEmailCode(c *gin.Context) {
	var req api.VerifyEmailCodeReq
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
	helper.Success(c, api.VerifyEmailCodeResp{Email: email, Verified: true}, "邮箱验证码校验通过")
}

// verifyEmailCode 校验并消费注册邮箱验证码：通过返回空串，失败返回给用户看的错误提示。
func verifyEmailCode(email, code string) string {
	return checkEmailCode(emailPurposeRegister, email, code, true)
}

// SendPasswordChangeEmailCode 向当前用户绑定邮箱发送修改密码验证码。
func SendPasswordChangeEmailCode(email string) (int, string, string) {
	code, errMsg := reserveEmailCode(emailPurposeChangePassword, email, time.Now())
	if errMsg != "" {
		return 0, "", errMsg
	}
	return deliverEmailCode(emailPurposeChangePassword, email, code, true)
}

// VerifyPasswordChangeEmailCode 校验并消费修改密码邮箱验证码，通过返回空串。
func VerifyPasswordChangeEmailCode(email, code string) string {
	return checkEmailCode(emailPurposeChangePassword, email, code, true)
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
	if entry.attempts >= LoadSettings().EmailCodeMaxAttempts {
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

package admin

import (
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/helper"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const handoffTicketTTL = 60 * time.Second

type handoffTicket struct {
	resp      LoginResp
	expiresAt time.Time
}

// 交接票据保存在进程内存中：60 秒有效、一次性使用，避免把 JWT 放进跳转 URL。
var handoffStore = struct {
	sync.Mutex
	tickets map[string]handoffTicket
}{tickets: make(map[string]handoffTicket)}

// CreateHandoffTicket 为当前登录管理员签发一次性后台登录票据。
// 请求示例：POST /admin/handoff/ticket（需要管理员 Authorization: Bearer <token>）
func (r loginManagement) CreateHandoffTicket(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok || info.Role != 1 {
		helper.Error(c, http.StatusForbidden, "需要管理员权限")
		return
	}

	header := strings.TrimSpace(c.GetHeader("Authorization"))
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		return
	}
	token := strings.TrimSpace(header[len(prefix):])
	if token == "" {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		return
	}

	var u model.User
	if err := dao.Db.Select("id, nickname, email, role").First(&u, info.UID).Error; err != nil {
		helper.Error(c, 1, "用户不存在")
		return
	}
	if u.Role != 1 {
		helper.Error(c, http.StatusForbidden, "需要管理员权限")
		return
	}

	ticket, err := generateHandoffTicket()
	if err != nil {
		helper.Error(c, 1, "生成登录票据失败，请稍后重试")
		return
	}

	now := time.Now()
	handoffStore.Lock()
	for key, item := range handoffStore.tickets {
		if now.After(item.expiresAt) {
			delete(handoffStore.tickets, key)
		}
	}
	handoffStore.tickets[ticket] = handoffTicket{
		resp: LoginResp{
			ID:       u.ID,
			Token:    token,
			Nickname: u.Nickname,
			Email:    u.Email,
			Role:     u.Role,
		},
		expiresAt: now.Add(handoffTicketTTL),
	}
	handoffStore.Unlock()

	helper.Success(c, gin.H{
		"ticket":             ticket,
		"expires_in_seconds": int(handoffTicketTTL.Seconds()),
	}, "已生成登录票据")
}

// ExchangeHandoffTicket 用一次性票据兑换管理员登录态，票据兑换后立即失效。
// 请求示例：POST /admin/handoff/exchange {"ticket":"..."}
func (r loginManagement) ExchangeHandoffTicket(c *gin.Context) {
	var req struct {
		Ticket string `json:"ticket" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "登录票据不能为空")
		return
	}
	ticket := strings.TrimSpace(req.Ticket)

	now := time.Now()
	handoffStore.Lock()
	item, ok := handoffStore.tickets[ticket]
	if ok {
		delete(handoffStore.tickets, ticket)
	}
	handoffStore.Unlock()
	if !ok || now.After(item.expiresAt) {
		helper.Error(c, 1, "登录票据无效或已过期，请重新登录")
		return
	}

	helper.Success(c, item.resp, "登录成功")
}

func generateHandoffTicket() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

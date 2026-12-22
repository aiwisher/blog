package chat

import (
	chatcore "blog/chat"
	"blog/config"
	"blog/dao"
	"blog/dao/auth"
	"blog/helper"
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type messageItem struct {
	ID              int64  `json:"id"`
	UserID          int64  `json:"user_id"`
	Username        string `json:"username"`
	Avatar          string `json:"avatar,omitempty"`
	Content         string `json:"content"`
	ReplyToID       int64  `json:"reply_to_id,omitempty"`
	ReplyToUsername string `json:"reply_to_username,omitempty"`
	ReplyToContent  string `json:"reply_to_content,omitempty"`
	IPRegion        string `json:"ip_region,omitempty"`
	CreatedAt       string `json:"created_at"`
}

// Healthz 健康检查：确认数据库可连接。
func Healthz(c *gin.Context) {
	sqlDB, err := dao.Db.DB()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "db": "ok"})
}

// GetMessages 历史消息分页：GET /api/messages?before_id=&limit=50，只返回 status=1 的消息。
func GetMessages(c *gin.Context) {
	beforeID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("before_id")), 10, 64)
	limit, _ := strconv.Atoi(strings.TrimSpace(c.Query("limit")))
	if limit <= 0 {
		limit = 50
	}
	if limit > chatcore.MaxHistoryLimit {
		limit = chatcore.MaxHistoryLimit
	}

	list, err := chatcore.QueryHistory(beforeID, limit)
	if err != nil {
		helper.Error(c, 1, "加载历史消息失败")
		return
	}
	items := make([]messageItem, 0, len(list))
	for _, msg := range list {
		items = append(items, messageItem{
			ID:              msg.ID,
			UserID:          msg.UserID,
			Username:        msg.Username,
			Avatar:          msg.Avatar,
			Content:         msg.Content,
			ReplyToID:       msg.ReplyToID,
			ReplyToUsername: msg.ReplyToUsername,
			ReplyToContent:  msg.ReplyToContent,
			IPRegion:        msg.IPRegion,
			CreatedAt:       msg.CreatedAt.Format(time.RFC3339),
		})
	}
	helper.Success(c, gin.H{
		"messages": items,
		"limit":    limit,
		"has_more": len(items) == limit,
	}, "ok")
}

// GetMe 返回当前登录用户的聊天室状态，供前端重连前检查登录态是否仍有效。
func GetMe(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "请先登录"})
		return
	}
	user, err := chatcore.LoadUserState(info.UID)
	if err != nil {
		if errors.Is(err, chatcore.ErrUserNotFound) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "账号不可用"})
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "服务暂时不可用"})
		return
	}
	helper.Success(c, gin.H{
		"id":                user.ID,
		"nickname":          user.Nickname,
		"role":              user.Role,
		"real_name_status":  user.RealNameStatus,
		"muted_until":       user.MutedUntil,
		"banned_forever":    user.BannedForever,
		"banned_until":      user.BannedUntil,
		"require_real_name": config.GetChatConfig().RequireRealName,
	}, "ok")
}

type createReportReq struct {
	MessageID int64  `json:"message_id" binding:"required"`
	Reason    string `json:"reason" binding:"required"`
}

// RecallMessage 撤回自己在 2 分钟内发送的消息：POST /api/messages/:id/recall。
func RecallMessage(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "请先登录"})
		return
	}
	id, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "消息ID不合法")
		return
	}
	if err := chatcore.RecallMessage(id, info.UID); err != nil {
		switch {
		case errors.Is(err, chatcore.ErrMessageNotFound):
			helper.Error(c, 1, "消息不存在或已撤回")
		case errors.Is(err, chatcore.ErrNotMessageOwner):
			helper.Error(c, 1, "只能撤回自己的消息")
		case errors.Is(err, chatcore.ErrRecallExpired):
			helper.Error(c, 1, "超过 2 分钟的消息不能撤回")
		default:
			helper.Error(c, 1, "撤回失败，请稍后重试")
		}
		return
	}
	username := ""
	if user, err := chatcore.LoadUserState(info.UID); err == nil {
		username = user.Nickname
	}
	if service := chatcore.Default(); service != nil {
		service.Broadcast(chatcore.RecallEvent(id, info.UID, username))
	}
	helper.Success(c, gin.H{"id": id}, "消息已撤回")
}

// CreateReport 举报消息：POST /api/reports {message_id, reason}。
func CreateReport(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "请先登录"})
		return
	}
	var req createReportReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "消息编号和举报理由不能为空")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	length := utf8.RuneCountInString(reason)
	if length < 2 {
		helper.Error(c, 1, "举报理由至少 2 个字")
		return
	}
	if length > 200 {
		helper.Error(c, 1, "举报理由不能超过 200 字")
		return
	}

	reportID, err := chatcore.CreateReport(req.MessageID, info.UID, reason)
	if err != nil {
		switch {
		case errors.Is(err, chatcore.ErrMessageNotFound):
			helper.Error(c, 1, "消息不存在或已被删除")
		case errors.Is(err, chatcore.ErrSelfReport):
			helper.Error(c, 1, "不能举报自己的消息")
		case errors.Is(err, chatcore.ErrDuplicateReport):
			helper.Error(c, 1, "你已举报过该消息")
		default:
			helper.Error(c, 1, "举报提交失败，请稍后重试")
		}
		return
	}
	helper.Success(c, gin.H{"id": reportID}, "举报已提交")
}

// Logout 递增 token_version 使旧 JWT 在聊天室立即失效。
func Logout(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "请先登录"})
		return
	}
	if err := chatcore.IncrementTokenVersion(info.UID); err != nil {
		helper.Error(c, 1, "退出登录失败，请稍后重试")
		return
	}
	uid := info.UID
	chatcore.RecordAudit(uid, "logout", "user", &uid, nil, c.ClientIP())
	helper.Success(c, nil, "已退出登录")
}

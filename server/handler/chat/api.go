package chat

import (
	api "blog/api/chat"
	"blog/config"
	"blog/dao"
	"blog/dao/auth"
	"blog/helper"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

// Healthz 健康检查：确认数据库可连接。
func (handler) Healthz(c *gin.Context) {
	sqlDB, err := dao.Db.DB()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, api.HealthzResp{Status: "error"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, api.HealthzResp{Status: "error"})
		return
	}
	c.JSON(http.StatusOK, api.HealthzResp{Status: "ok", DB: "ok"})
}

// GetMessages 历史消息分页：GET /api/messages?before_id=&limit=50，只返回 status=1 的消息。
func (handler) GetMessages(c *gin.Context) {
	settings := LoadSettings()
	var req api.GetMessagesReq
	req.BeforeID, _ = strconv.ParseInt(strings.TrimSpace(c.Query("before_id")), 10, 64)
	req.Limit, _ = strconv.Atoi(strings.TrimSpace(c.Query("limit")))
	if req.Limit <= 0 {
		req.Limit = settings.InitialHistoryLimit
	}
	if req.Limit > settings.MaxHistoryLimit {
		req.Limit = settings.MaxHistoryLimit
	}

	list, err := QueryHistory(req.BeforeID, req.Limit)
	if err != nil {
		helper.Error(c, 1, "加载历史消息失败")
		return
	}
	items := make([]api.MessageItem, 0, len(list))
	for _, msg := range list {
		items = append(items, api.MessageItem{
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
	helper.Success(c, api.GetMessagesResp{
		Messages: items,
		Limit:    req.Limit,
		HasMore:  len(items) == req.Limit,
	}, "ok")
}

// GetMe 返回当前登录用户的聊天室状态，供前端重连前检查登录态是否仍有效。
func (handler) GetMe(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, api.ErrorResp{Code: 401, Msg: "请先登录"})
		return
	}
	user, err := LoadUserState(info.UID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, api.ErrorResp{Code: 401, Msg: "账号不可用"})
			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, api.ErrorResp{Code: 500, Msg: "服务暂时不可用"})
		return
	}
	helper.Success(c, api.GetMeResp{
		ID:              user.ID,
		Nickname:        user.Nickname,
		Role:            user.Role,
		RealNameStatus:  user.RealNameStatus,
		MutedUntil:      user.MutedUntil,
		BannedForever:   user.BannedForever,
		BannedUntil:     user.BannedUntil,
		RequireRealName: LoadSettings().RequireRealName || config.GetChatConfig().RequireRealName,
	}, "ok")
}

// RecallMessage 撤回自己在 2 分钟内发送的消息：POST /api/messages/:id/recall。
func (handler) RecallMessage(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, api.ErrorResp{Code: 401, Msg: "请先登录"})
		return
	}
	var req api.RecallMessageReq
	var err error
	req.ID, err = strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || req.ID <= 0 {
		helper.Error(c, 1, "消息ID不合法")
		return
	}
	if err := RecallMessage(req.ID, info.UID); err != nil {
		switch {
		case errors.Is(err, ErrMessageNotFound):
			helper.Error(c, 1, "消息不存在或已撤回")
		case errors.Is(err, ErrNotMessageOwner):
			helper.Error(c, 1, "只能撤回自己的消息")
		case errors.Is(err, ErrRecallExpired):
			helper.Error(c, 1, fmt.Sprintf("超过 %d 分钟的消息不能撤回", int(LoadSettings().RecallWindow.Minutes())))
		default:
			helper.Error(c, 1, "撤回失败，请稍后重试")
		}
		return
	}
	username := ""
	if user, err := LoadUserState(info.UID); err == nil {
		username = user.Nickname
	}
	if service := Default(); service != nil {
		service.Broadcast(RecallEvent(req.ID, info.UID, username))
	}
	helper.Success(c, api.RecallMessageResp{ID: req.ID}, "消息已撤回")
}

// CreateReport 举报消息：POST /api/reports {message_id, reason}。
func (handler) CreateReport(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, api.ErrorResp{Code: 401, Msg: "请先登录"})
		return
	}
	var req api.CreateReportReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "消息编号和举报理由不能为空")
		return
	}
	reason := strings.TrimSpace(req.Reason)
	length := utf8.RuneCountInString(reason)
	settings := LoadSettings()
	if length < settings.ReportReasonMinLength {
		helper.Error(c, 1, fmt.Sprintf("举报理由至少 %d 个字", settings.ReportReasonMinLength))
		return
	}
	if length > settings.ReportReasonMaxLength {
		helper.Error(c, 1, fmt.Sprintf("举报理由不能超过 %d 字", settings.ReportReasonMaxLength))
		return
	}

	reportID, err := CreateReport(req.MessageID, info.UID, reason)
	if err != nil {
		switch {
		case errors.Is(err, ErrMessageNotFound):
			helper.Error(c, 1, "消息不存在或已被删除")
		case errors.Is(err, ErrSelfReport):
			helper.Error(c, 1, "不能举报自己的消息")
		case errors.Is(err, ErrDuplicateReport):
			helper.Error(c, 1, "你已举报过该消息")
		default:
			helper.Error(c, 1, "举报提交失败，请稍后重试")
		}
		return
	}
	helper.Success(c, api.CreateReportResp{ID: reportID}, "举报已提交")
}

// Logout 递增 token_version 使旧 JWT 在聊天室立即失效。
func (handler) Logout(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		c.AbortWithStatusJSON(http.StatusUnauthorized, api.ErrorResp{Code: 401, Msg: "请先登录"})
		return
	}
	if err := IncrementTokenVersion(info.UID); err != nil {
		helper.Error(c, 1, "退出登录失败，请稍后重试")
		return
	}
	uid := info.UID
	RecordAudit(uid, "logout", "user", &uid, nil, c.ClientIP())
	helper.Success(c, api.LogoutResp{}, "已退出登录")
}

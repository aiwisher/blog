package chat

import (
	chatcore "blog/chat"
	"blog/dao/auth"
	"blog/helper"
	"errors"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func actorID(c *gin.Context) int64 {
	info, ok := auth.Get(c)
	if !ok {
		return 0
	}
	return info.UID
}

func chatError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, chatcore.ErrUserNotFound):
		helper.Error(c, 1, "用户不存在")
	case errors.Is(err, chatcore.ErrMessageNotFound):
		helper.Error(c, 1, "消息不存在")
	case errors.Is(err, chatcore.ErrReportNotFound):
		helper.Error(c, 1, "举报工单不存在")
	case errors.Is(err, chatcore.ErrReportHandled):
		helper.Error(c, 1, "举报工单已处理")
	case errors.Is(err, chatcore.ErrTargetAdmin):
		helper.Error(c, 1, "不能操作管理员账号")
	case errors.Is(err, chatcore.ErrUserNotBanned):
		helper.Error(c, 1, "该用户不在黑名单中")
	case errors.Is(err, chatcore.ErrUserNotMuted):
		helper.Error(c, 1, "该用户当前不在禁言中")
	default:
		log.Printf("聊天室管理操作失败: %v", err)
		helper.Error(c, 1, "操作失败，请稍后重试")
	}
}

type muteReq struct {
	UserID  int64 `json:"user_id" binding:"required"`
	Minutes int   `json:"minutes" binding:"required"`
}

// AdminMute 禁言用户：POST /api/admin/mute {user_id, minutes}。
func AdminMute(c *gin.Context) {
	var req muteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "用户ID和禁言分钟数不能为空")
		return
	}
	if req.Minutes < 1 || req.Minutes > 43200 {
		helper.Error(c, 1, "禁言时长需在 1~43200 分钟之间")
		return
	}
	until, err := chatcore.MuteUser(req.UserID, req.Minutes, actorID(c), c.ClientIP(), "manual", nil, "")
	if err != nil {
		chatError(c, err)
		return
	}
	if service := chatcore.Default(); service != nil {
		service.NotifyMuted(req.UserID, req.Minutes)
	}
	helper.Success(c, gin.H{
		"user_id":     req.UserID,
		"minutes":     req.Minutes,
		"muted_until": until.Format(time.RFC3339),
	}, "已禁言用户")
}

type kickReq struct {
	UserID int64 `json:"user_id" binding:"required"`
}

// AdminKick 踢下线：POST /api/admin/kick {user_id}。
func AdminKick(c *gin.Context) {
	var req kickReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "用户ID不能为空")
		return
	}
	target, err := chatcore.LoadUserState(req.UserID)
	if err != nil {
		chatError(c, err)
		return
	}
	if target.Role == 1 {
		chatError(c, chatcore.ErrTargetAdmin)
		return
	}
	// 递增 token_version 使旧 JWT 立即失效，防止被踢用户直接拿原令牌重连。
	if err := chatcore.IncrementTokenVersion(req.UserID); err != nil {
		log.Printf("踢下线时递增 token_version 失败 user=%d: %v", req.UserID, err)
		helper.Error(c, 1, "操作失败，请稍后重试")
		return
	}
	uid := req.UserID
	chatcore.RecordAudit(actorID(c), "kick", "user", &uid, map[string]any{"invalidate_token": true}, c.ClientIP())
	if service := chatcore.Default(); service != nil {
		service.KickUser(req.UserID, chatcore.CloseCodeKicked, "你已被管理员移出聊天室，请重新登录")
	}
	helper.Success(c, gin.H{"user_id": req.UserID}, "已踢下线")
}

type banReq struct {
	UserID    int64  `json:"user_id" binding:"required"`
	Hours     int    `json:"hours"`
	Permanent bool   `json:"permanent"`
	Reason    string `json:"reason"`
}

// AdminBan 封禁用户：POST /api/admin/ban {user_id, permanent, hours?, reason?}。
// permanent=true 为永久封禁；否则 hours 需在 1~8760 之间。封禁后递增 token_version 并踢下线。
func AdminBan(c *gin.Context) {
	var req banReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "用户ID不能为空")
		return
	}
	if !req.Permanent && (req.Hours < 1 || req.Hours > 8760) {
		helper.Error(c, 1, "限时封禁时长需在 1~8760 小时之间")
		return
	}
	until, err := chatcore.BanUser(req.UserID, req.Hours, req.Permanent, req.Reason, actorID(c), c.ClientIP())
	if err != nil {
		chatError(c, err)
		return
	}
	if service := chatcore.Default(); service != nil {
		service.KickUser(req.UserID, chatcore.CloseCodeBanned, "账号已被封禁")
	}
	resp := gin.H{
		"user_id":        req.UserID,
		"permanent":      req.Permanent,
		"hours":          req.Hours,
		"reason":         strings.TrimSpace(req.Reason),
		"banned_forever": req.Permanent,
	}
	if until != nil {
		resp["banned_until"] = until.Format(time.RFC3339)
	} else {
		resp["banned_until"] = nil
	}
	helper.Success(c, resp, "已封禁用户")
}

// AdminBanList 聊天室黑名单：GET /api/admin/chat/banlist，返回当前生效的永久/限时封禁用户。
func AdminBanList(c *gin.Context) {
	limit, _ := strconv.Atoi(strings.TrimSpace(c.Query("limit")))
	items, err := chatcore.ListBannedUsers(limit)
	if err != nil {
		helper.Error(c, 1, "加载黑名单失败")
		return
	}
	helper.Success(c, gin.H{"list": items, "total": len(items)}, "ok")
}

type unbanReq struct {
	UserID int64 `json:"user_id" binding:"required"`
}

// AdminUnban 解除封禁（移出黑名单）：POST /api/admin/chat/unban {user_id}。
func AdminUnban(c *gin.Context) {
	var req unbanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "用户ID不能为空")
		return
	}
	if err := chatcore.UnbanUser(req.UserID, actorID(c), c.ClientIP()); err != nil {
		chatError(c, err)
		return
	}
	helper.Success(c, gin.H{"user_id": req.UserID}, "已解除封禁")
}

// AdminDeleteMessage 软删除消息并广播 delete 事件：DELETE /api/admin/messages/:id。
func AdminDeleteMessage(c *gin.Context) {
	id, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "消息ID不合法")
		return
	}
	if err := chatcore.SoftDeleteMessage(id, actorID(c), c.ClientIP(), "manual", nil); err != nil {
		chatError(c, err)
		return
	}
	if service := chatcore.Default(); service != nil {
		service.Broadcast(chatcore.DeleteEvent(id))
	}
	helper.Success(c, gin.H{"id": id}, "消息已删除")
}

// AdminListReports 举报工单列表：GET /api/admin/reports?status=0&limit=50。
func AdminListReports(c *gin.Context) {
	status := int8(-1)
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 0 || value > 2 {
			helper.Error(c, 1, "status 参数不合法")
			return
		}
		status = int8(value)
	}
	limit, _ := strconv.Atoi(strings.TrimSpace(c.Query("limit")))
	items, err := chatcore.ListReports(status, limit)
	if err != nil {
		helper.Error(c, 1, "加载举报列表失败")
		return
	}
	helper.Success(c, gin.H{"reports": items, "total": len(items)}, "ok")
}

type handleReportReq struct {
	Action  string `json:"action" binding:"required"`
	Minutes int    `json:"minutes"`
}

// AdminHandleReport 处理举报：POST /api/admin/reports/:id/handle {action: delete|mute|dismiss, minutes?}。
func AdminHandleReport(c *gin.Context) {
	id, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "工单ID不合法")
		return
	}
	var req handleReportReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "处置动作不能为空")
		return
	}
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action != "delete" && action != "mute" && action != "dismiss" {
		helper.Error(c, 1, "处置动作仅支持 delete、mute、dismiss")
		return
	}
	if action == "mute" && req.Minutes < 0 {
		helper.Error(c, 1, "禁言分钟数不能为负数")
		return
	}
	result, err := chatcore.HandleReport(id, actorID(c), action, req.Minutes, c.ClientIP())
	if err != nil {
		chatError(c, err)
		return
	}
	service := chatcore.Default()
	if service != nil {
		if result.DeletedMessageID > 0 {
			service.Broadcast(chatcore.DeleteEvent(result.DeletedMessageID))
		}
		if result.MutedUserID > 0 {
			service.NotifyMuted(result.MutedUserID, result.MutedMinutes)
		}
	}
	resp := gin.H{
		"report_id":          result.ReportID,
		"action":             result.Action,
		"deleted_message_id": result.DeletedMessageID,
		"muted_user_id":      result.MutedUserID,
	}
	if result.MutedUntil != nil {
		resp["muted_until"] = result.MutedUntil.Format(time.RFC3339)
	}
	helper.Success(c, resp, "举报已处理")
}

// AdminListMessages 后台消息管理：GET /api/admin/messages?page=1&pageSize=10&keyword=&status=
func AdminListMessages(c *gin.Context) {
	page, _ := strconv.Atoi(strings.TrimSpace(c.Query("page")))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(strings.TrimSpace(c.Query("pageSize")))
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	status := int8(-1)
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || (value != 0 && value != 1) {
			helper.Error(c, 1, "status 参数不合法")
			return
		}
		status = int8(value)
	}
	keyword := strings.TrimSpace(c.Query("keyword"))
	userID, _ := strconv.ParseInt(strings.TrimSpace(c.Query("user_id")), 10, 64)
	if userID < 0 {
		userID = 0
	}
	items, total, err := chatcore.ListAdminMessages(keyword, status, userID, page, pageSize)
	if err != nil {
		helper.Error(c, 1, "加载聊天消息失败")
		return
	}
	helper.Success(c, gin.H{
		"list":     items,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}, "ok")
}

// AdminListUsers 后台全部用户列表：GET /api/admin/chat/users?page=1&pageSize=10&keyword=&status=
func AdminListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(strings.TrimSpace(c.Query("page")))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(strings.TrimSpace(c.Query("pageSize")))
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	status := int8(-1)
	if raw := strings.TrimSpace(c.Query("status")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < -1 || value > 2 {
			helper.Error(c, 1, "status 参数不合法")
			return
		}
		status = int8(value)
	}
	items, total, err := chatcore.ListAdminUsers(strings.TrimSpace(c.Query("keyword")), status, page, pageSize)
	if err != nil {
		helper.Error(c, 1, "加载用户列表失败")
		return
	}
	helper.Success(c, gin.H{
		"list":     items,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	}, "ok")
}

// AdminUserComments 查看用户最近评论：GET /api/admin/chat/user-comments?user_id=&limit=30
func AdminUserComments(c *gin.Context) {
	userID, err := strconv.ParseInt(strings.TrimSpace(c.Query("user_id")), 10, 64)
	if err != nil || userID <= 0 {
		helper.Error(c, 1, "用户ID不合法")
		return
	}
	limit, _ := strconv.Atoi(strings.TrimSpace(c.Query("limit")))
	items, total, err := chatcore.ListUserComments(userID, limit)
	if err != nil {
		helper.Error(c, 1, "加载用户评论失败")
		return
	}
	helper.Success(c, gin.H{
		"list":  items,
		"total": total,
	}, "ok")
}

// AdminOnlineUsers 当前在线聊天用户：GET /api/admin/chat/online
func AdminOnlineUsers(c *gin.Context) {
	service := chatcore.Default()
	list := []chatcore.OnlineUser{}
	if service != nil {
		list = service.OnlineUsers()
	}
	muted, err := chatcore.ListMutedUsers(200)
	if err == nil && len(muted) > 0 {
		mutedMap := make(map[int64]time.Time, len(muted))
		for _, item := range muted {
			if item.MutedUntil != nil {
				mutedMap[item.UserID] = *item.MutedUntil
			}
		}
		for i := range list {
			if until, ok := mutedMap[list[i].UserID]; ok {
				value := until
				list[i].MutedUntil = &value
			}
		}
	}
	connections := 0
	for _, item := range list {
		connections += item.Connections
	}
	helper.Success(c, gin.H{
		"list":               list,
		"total":              len(list),
		"online_count":       len(list),
		"online_connections": connections,
	}, "ok")
}

// AdminMutedList 禁言名单：GET /api/admin/chat/muted
func AdminMutedList(c *gin.Context) {
	limit, _ := strconv.Atoi(strings.TrimSpace(c.Query("limit")))
	items, err := chatcore.ListMutedUsers(limit)
	if err != nil {
		helper.Error(c, 1, "加载禁言名单失败")
		return
	}
	helper.Success(c, gin.H{"list": items, "total": len(items)}, "ok")
}

type unmuteReq struct {
	UserID int64 `json:"user_id" binding:"required"`
}

// AdminUnmute 解除禁言：POST /api/admin/chat/unmute {user_id}。
func AdminUnmute(c *gin.Context) {
	var req unmuteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "用户ID不能为空")
		return
	}
	if err := chatcore.UnmuteUser(req.UserID, actorID(c), c.ClientIP()); err != nil {
		chatError(c, err)
		return
	}
	if service := chatcore.Default(); service != nil {
		service.SendToUser(req.UserID, chatcore.UnmutedEvent())
	}
	helper.Success(c, gin.H{"user_id": req.UserID}, "已解除禁言")
}

// AdminChatSettings 读取聊天室全局设置：GET /api/admin/chat/settings
func AdminChatSettings(c *gin.Context) {
	setting, err := chatcore.GetChatSetting()
	if err != nil {
		helper.Error(c, 1, "加载聊天室设置失败")
		return
	}
	helper.Success(c, gin.H{
		"global_muted": setting.GlobalMuted,
		"updated_by":   setting.UpdatedBy,
		"updated_at":   setting.UpdatedAt,
	}, "ok")
}

type globalMuteReq struct {
	Enabled *bool `json:"enabled" binding:"required"`
}

// AdminSetGlobalMute 开启/关闭全员禁言：POST /api/admin/chat/mute-all {enabled}。
// 只限制非管理员用户发言，不封禁账号；设置持久化并通过 WebSocket 广播给在线用户。
func AdminSetGlobalMute(c *gin.Context) {
	var req globalMuteReq
	if err := c.ShouldBindJSON(&req); err != nil || req.Enabled == nil {
		helper.Error(c, 1, "enabled 参数不能为空")
		return
	}
	enabled := *req.Enabled
	setting, err := chatcore.SetGlobalMuted(enabled, actorID(c), c.ClientIP())
	if err != nil {
		helper.Error(c, 1, "设置全员禁言失败")
		return
	}
	service := chatcore.Default()
	if service != nil {
		service.Broadcast(chatcore.GlobalMuteEvent(enabled))
		if enabled {
			service.Broadcast(chatcore.SystemEvent("管理员已开启全员禁言，非管理员用户暂时无法发言"))
		} else {
			service.Broadcast(chatcore.SystemEvent("管理员已关闭全员禁言"))
		}
	}
	msg := "已关闭全员禁言"
	if enabled {
		msg = "已开启全员禁言"
	}
	helper.Success(c, gin.H{
		"global_muted": setting.GlobalMuted,
		"updated_by":   setting.UpdatedBy,
		"updated_at":   setting.UpdatedAt,
	}, msg)
}

// AdminChatStats 后台聊天室概览：GET /api/admin/chat/stats
func AdminChatStats(c *gin.Context) {
	stats, err := chatcore.GetChatStats()
	if err != nil {
		helper.Error(c, 1, "加载聊天室统计失败")
		return
	}
	onlineAccounts := 0
	onlineConnections := 0
	if service := chatcore.Default(); service != nil {
		list := service.OnlineUsers()
		onlineAccounts = len(list)
		for _, item := range list {
			onlineConnections += item.Connections
		}
	}
	helper.Success(c, gin.H{
		"online_count":       onlineAccounts,
		"online_connections": onlineConnections,
		"total_messages":     stats.TotalMessages,
		"today_messages":     stats.TodayMessages,
		"normal_messages":    stats.NormalMessages,
		"deleted_messages":   stats.DeletedMessages,
		"total_reports":      stats.TotalReports,
		"pending_reports":    stats.PendingReports,
		"muted_users":        stats.MutedUsers,
		"banned_users":       stats.BannedUsers,
	}, "ok")
}

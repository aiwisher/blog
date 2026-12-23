package chat

import (
	api "blog/api/chat"
	"blog/dao/auth"
	"blog/helper"
	"errors"
	"fmt"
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
	case errors.Is(err, ErrUserNotFound):
		helper.Error(c, 1, "用户不存在")
	case errors.Is(err, ErrMessageNotFound):
		helper.Error(c, 1, "消息不存在")
	case errors.Is(err, ErrReportNotFound):
		helper.Error(c, 1, "举报工单不存在")
	case errors.Is(err, ErrReportHandled):
		helper.Error(c, 1, "举报工单已处理")
	case errors.Is(err, ErrTargetAdmin):
		helper.Error(c, 1, "不能操作管理员账号")
	case errors.Is(err, ErrUserNotBanned):
		helper.Error(c, 1, "该用户不在黑名单中")
	case errors.Is(err, ErrUserNotMuted):
		helper.Error(c, 1, "该用户当前不在禁言中")
	default:
		log.Printf("聊天室管理操作失败: %v", err)
		helper.Error(c, 1, "操作失败，请稍后重试")
	}
}

// AdminMute 禁言用户：POST /api/admin/mute {user_id, minutes}。
func (handler) AdminMute(c *gin.Context) {
	var req api.MuteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "用户ID和禁言分钟数不能为空")
		return
	}
	if req.Minutes < 1 || req.Minutes > LoadSettings().MaxMuteMinutes {
		helper.Error(c, 1, fmt.Sprintf("禁言时长需在 1~%d 分钟之间", LoadSettings().MaxMuteMinutes))
		return
	}
	until, err := MuteUser(req.UserID, req.Minutes, actorID(c), c.ClientIP(), "manual", nil, "")
	if err != nil {
		chatError(c, err)
		return
	}
	if service := Default(); service != nil {
		service.NotifyMuted(req.UserID, req.Minutes)
	}
	helper.Success(c, api.AdminMuteResp{
		UserID:     req.UserID,
		Minutes:    req.Minutes,
		MutedUntil: until.Format(time.RFC3339),
	}, "已禁言用户")
}

// AdminKick 踢下线：POST /api/admin/kick {user_id}。
func (handler) AdminKick(c *gin.Context) {
	var req api.KickReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "用户ID不能为空")
		return
	}
	target, err := LoadUserState(req.UserID)
	if err != nil {
		chatError(c, err)
		return
	}
	if target.Role == 1 {
		chatError(c, ErrTargetAdmin)
		return
	}
	// 递增 token_version 使旧 JWT 立即失效，防止被踢用户直接拿原令牌重连。
	if err := IncrementTokenVersion(req.UserID); err != nil {
		log.Printf("踢下线时递增 token_version 失败 user=%d: %v", req.UserID, err)
		helper.Error(c, 1, "操作失败，请稍后重试")
		return
	}
	uid := req.UserID
	RecordAudit(actorID(c), "kick", "user", &uid, map[string]any{"invalidate_token": true}, c.ClientIP())
	if service := Default(); service != nil {
		service.KickUser(req.UserID, CloseCodeKicked, "你已被管理员移出聊天室，请重新登录")
	}
	helper.Success(c, api.AdminKickResp{UserID: req.UserID}, "已踢下线")
}

// AdminBan 封禁用户：POST /api/admin/ban {user_id, permanent, hours?, reason?}。
// permanent=true 为永久封禁；否则 hours 需在 1~8760 之间。封禁后递增 token_version 并踢下线。
func (handler) AdminBan(c *gin.Context) {
	var req api.BanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "用户ID不能为空")
		return
	}
	if !req.Permanent && (req.Hours < 1 || req.Hours > LoadSettings().MaxBanHours) {
		helper.Error(c, 1, fmt.Sprintf("限时封禁时长需在 1~%d 小时之间", LoadSettings().MaxBanHours))
		return
	}
	until, err := BanUser(req.UserID, req.Hours, req.Permanent, req.Reason, actorID(c), c.ClientIP())
	if err != nil {
		chatError(c, err)
		return
	}
	if service := Default(); service != nil {
		service.KickUser(req.UserID, CloseCodeBanned, "账号已被封禁")
	}
	var bannedUntil *string
	if until != nil {
		value := until.Format(time.RFC3339)
		bannedUntil = &value
	}
	helper.Success(c, api.AdminBanResp{
		UserID:        req.UserID,
		Permanent:     req.Permanent,
		Hours:         req.Hours,
		Reason:        strings.TrimSpace(req.Reason),
		BannedForever: req.Permanent,
		BannedUntil:   bannedUntil,
	}, "已封禁用户")
}

// AdminBanList 聊天室黑名单：GET /api/admin/chat/banlist，返回当前生效的永久/限时封禁用户。
func (handler) AdminBanList(c *gin.Context) {
	var req api.AdminBanListReq
	req.Limit, _ = strconv.Atoi(strings.TrimSpace(c.Query("limit")))
	items, err := ListBannedUsers(req.Limit)
	if err != nil {
		helper.Error(c, 1, "加载黑名单失败")
		return
	}
	helper.Success(c, api.AdminBanListResp{List: items, Total: len(items)}, "ok")
}

// AdminUnban 解除封禁（移出黑名单）：POST /api/admin/chat/unban {user_id}。
func (handler) AdminUnban(c *gin.Context) {
	var req api.UnbanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "用户ID不能为空")
		return
	}
	if err := UnbanUser(req.UserID, actorID(c), c.ClientIP()); err != nil {
		chatError(c, err)
		return
	}
	helper.Success(c, api.AdminUnbanResp{UserID: req.UserID}, "已解除封禁")
}

// AdminDeleteMessage 软删除消息并广播 delete 事件：DELETE /api/admin/messages/:id。
func (handler) AdminDeleteMessage(c *gin.Context) {
	var req api.AdminDeleteMessageReq
	var err error
	req.ID, err = strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || req.ID <= 0 {
		helper.Error(c, 1, "消息ID不合法")
		return
	}
	if err := SoftDeleteMessage(req.ID, actorID(c), c.ClientIP(), "manual", nil); err != nil {
		chatError(c, err)
		return
	}
	if service := Default(); service != nil {
		service.Broadcast(DeleteEvent(req.ID))
	}
	helper.Success(c, api.AdminDeleteMessageResp{ID: req.ID}, "消息已删除")
}

// AdminListReports 举报工单列表：GET /api/admin/reports?status=0&limit=50。
func (handler) AdminListReports(c *gin.Context) {
	var req api.AdminListReportsReq
	status := int8(-1)
	req.Status = strings.TrimSpace(c.Query("status"))
	if req.Status != "" {
		value, err := strconv.Atoi(req.Status)
		if err != nil || value < 0 || value > 2 {
			helper.Error(c, 1, "status 参数不合法")
			return
		}
		status = int8(value)
	}
	req.Limit, _ = strconv.Atoi(strings.TrimSpace(c.Query("limit")))
	items, err := ListReports(status, req.Limit)
	if err != nil {
		helper.Error(c, 1, "加载举报列表失败")
		return
	}
	helper.Success(c, api.AdminListReportsResp{Reports: items, Total: len(items)}, "ok")
}

// AdminHandleReport 处理举报：POST /api/admin/reports/:id/handle {action: delete|mute|dismiss, minutes?}。
func (handler) AdminHandleReport(c *gin.Context) {
	var req api.HandleReportReq
	var err error
	req.ID, err = strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || req.ID <= 0 {
		helper.Error(c, 1, "工单ID不合法")
		return
	}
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
	result, err := HandleReport(req.ID, actorID(c), action, req.Minutes, c.ClientIP())
	if err != nil {
		chatError(c, err)
		return
	}
	service := Default()
	if service != nil {
		if result.DeletedMessageID > 0 {
			service.Broadcast(DeleteEvent(result.DeletedMessageID))
		}
		if result.MutedUserID > 0 {
			service.NotifyMuted(result.MutedUserID, result.MutedMinutes)
		}
	}
	var mutedUntil *string
	if result.MutedUntil != nil {
		value := result.MutedUntil.Format(time.RFC3339)
		mutedUntil = &value
	}
	helper.Success(c, api.AdminHandleReportResp{
		ReportID:         result.ReportID,
		Action:           result.Action,
		DeletedMessageID: result.DeletedMessageID,
		MutedUserID:      result.MutedUserID,
		MutedUntil:       mutedUntil,
	}, "举报已处理")
}

// AdminListMessages 后台消息管理：GET /api/admin/messages?page=1&pageSize=10&keyword=&status=
func (handler) AdminListMessages(c *gin.Context) {
	var req api.AdminListMessagesReq
	req.Page, _ = strconv.Atoi(strings.TrimSpace(c.Query("page")))
	if req.Page < 1 {
		req.Page = 1
	}
	req.PageSize, _ = strconv.Atoi(strings.TrimSpace(c.Query("pageSize")))
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}
	status := int8(-1)
	req.Status = strings.TrimSpace(c.Query("status"))
	if req.Status != "" {
		value, err := strconv.Atoi(req.Status)
		if err != nil || (value != 0 && value != 1) {
			helper.Error(c, 1, "status 参数不合法")
			return
		}
		status = int8(value)
	}
	req.Keyword = strings.TrimSpace(c.Query("keyword"))
	req.UserID, _ = strconv.ParseInt(strings.TrimSpace(c.Query("user_id")), 10, 64)
	if req.UserID < 0 {
		req.UserID = 0
	}
	items, total, err := ListAdminMessages(req.Keyword, status, req.UserID, req.Page, req.PageSize)
	if err != nil {
		helper.Error(c, 1, "加载聊天消息失败")
		return
	}
	helper.Success(c, api.AdminListMessagesResp{
		List:     items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "ok")
}

// AdminListUsers 后台全部用户列表：GET /api/admin/chat/users?page=1&pageSize=10&keyword=&status=
func (handler) AdminListUsers(c *gin.Context) {
	var req api.AdminListUsersReq
	req.Page, _ = strconv.Atoi(strings.TrimSpace(c.Query("page")))
	if req.Page < 1 {
		req.Page = 1
	}
	req.PageSize, _ = strconv.Atoi(strings.TrimSpace(c.Query("pageSize")))
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}
	status := int8(-1)
	req.Status = strings.TrimSpace(c.Query("status"))
	if req.Status != "" {
		value, err := strconv.Atoi(req.Status)
		if err != nil || value < -1 || value > 2 {
			helper.Error(c, 1, "status 参数不合法")
			return
		}
		status = int8(value)
	}
	req.Keyword = strings.TrimSpace(c.Query("keyword"))
	items, total, err := ListAdminUsers(req.Keyword, status, req.Page, req.PageSize)
	if err != nil {
		helper.Error(c, 1, "加载用户列表失败")
		return
	}
	helper.Success(c, api.AdminListUsersResp{
		List:     items,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, "ok")
}

// AdminUserComments 查看用户最近评论：GET /api/admin/chat/user-comments?user_id=&limit=30
func (handler) AdminUserComments(c *gin.Context) {
	var req api.AdminUserCommentsReq
	var err error
	req.UserID, err = strconv.ParseInt(strings.TrimSpace(c.Query("user_id")), 10, 64)
	if err != nil || req.UserID <= 0 {
		helper.Error(c, 1, "用户ID不合法")
		return
	}
	req.Limit, _ = strconv.Atoi(strings.TrimSpace(c.Query("limit")))
	items, total, err := ListUserComments(req.UserID, req.Limit)
	if err != nil {
		helper.Error(c, 1, "加载用户评论失败")
		return
	}
	helper.Success(c, api.AdminUserCommentsResp{
		List:  items,
		Total: total,
	}, "ok")
}

// AdminOnlineUsers 当前在线聊天用户：GET /api/admin/chat/online
func (handler) AdminOnlineUsers(c *gin.Context) {
	service := Default()
	list := []api.OnlineUser{}
	if service != nil {
		list = service.OnlineUsers()
	}
	muted, err := ListMutedUsers(200)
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
	helper.Success(c, api.AdminOnlineUsersResp{
		List:              list,
		Total:             len(list),
		OnlineCount:       len(list),
		OnlineConnections: connections,
	}, "ok")
}

// AdminMutedList 禁言名单：GET /api/admin/chat/muted
func (handler) AdminMutedList(c *gin.Context) {
	var req api.AdminMutedListReq
	req.Limit, _ = strconv.Atoi(strings.TrimSpace(c.Query("limit")))
	items, err := ListMutedUsers(req.Limit)
	if err != nil {
		helper.Error(c, 1, "加载禁言名单失败")
		return
	}
	helper.Success(c, api.AdminMutedListResp{List: items, Total: len(items)}, "ok")
}

// AdminUnmute 解除禁言：POST /api/admin/chat/unmute {user_id}。
func (handler) AdminUnmute(c *gin.Context) {
	var req api.UnmuteReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "用户ID不能为空")
		return
	}
	if err := UnmuteUser(req.UserID, actorID(c), c.ClientIP()); err != nil {
		chatError(c, err)
		return
	}
	if service := Default(); service != nil {
		service.SendToUser(req.UserID, UnmutedEvent())
	}
	helper.Success(c, api.AdminUnmuteResp{UserID: req.UserID}, "已解除禁言")
}

// AdminChatSettings 读取聊天室全局设置：GET /api/admin/chat/settings
func (handler) AdminChatSettings(c *gin.Context) {
	setting, err := GetChatSetting()
	if err != nil {
		helper.Error(c, 1, "加载聊天室设置失败")
		return
	}
	helper.Success(c, api.AdminChatSettingsResp{
		GlobalMuted: setting.GlobalMuted,
		UpdatedBy:   setting.UpdatedBy,
		UpdatedAt:   setting.UpdatedAt,
	}, "ok")
}

// AdminSetGlobalMute 开启/关闭全员禁言：POST /api/admin/chat/mute-all {enabled}。
// 只限制非管理员用户发言，不封禁账号；设置持久化并通过 WebSocket 广播给在线用户。
func (handler) AdminSetGlobalMute(c *gin.Context) {
	var req api.GlobalMuteReq
	if err := c.ShouldBindJSON(&req); err != nil || req.Enabled == nil {
		helper.Error(c, 1, "enabled 参数不能为空")
		return
	}
	enabled := *req.Enabled
	setting, err := SetGlobalMuted(enabled, actorID(c), c.ClientIP())
	if err != nil {
		helper.Error(c, 1, "设置全员禁言失败")
		return
	}
	service := Default()
	if service != nil {
		service.Broadcast(GlobalMuteEvent(enabled))
		if enabled {
			service.Broadcast(SystemEvent("管理员已开启全员禁言，非管理员用户暂时无法发言"))
		} else {
			service.Broadcast(SystemEvent("管理员已关闭全员禁言"))
		}
	}
	msg := "已关闭全员禁言"
	if enabled {
		msg = "已开启全员禁言"
	}
	helper.Success(c, api.AdminChatSettingsResp{
		GlobalMuted: setting.GlobalMuted,
		UpdatedBy:   setting.UpdatedBy,
		UpdatedAt:   setting.UpdatedAt,
	}, msg)
}

// AdminChatStats 后台聊天室概览：GET /api/admin/chat/stats
func (handler) AdminChatStats(c *gin.Context) {
	stats, err := GetChatStats()
	if err != nil {
		helper.Error(c, 1, "加载聊天室统计失败")
		return
	}
	onlineAccounts := 0
	onlineConnections := 0
	if service := Default(); service != nil {
		list := service.OnlineUsers()
		onlineAccounts = len(list)
		for _, item := range list {
			onlineConnections += item.Connections
		}
	}
	helper.Success(c, api.AdminChatStatsResp{
		OnlineCount:       onlineAccounts,
		OnlineConnections: onlineConnections,
		TotalMessages:     stats.TotalMessages,
		TodayMessages:     stats.TodayMessages,
		NormalMessages:    stats.NormalMessages,
		DeletedMessages:   stats.DeletedMessages,
		TotalReports:      stats.TotalReports,
		PendingReports:    stats.PendingReports,
		MutedUsers:        stats.MutedUsers,
		BannedUsers:       stats.BannedUsers,
	}, "ok")
}

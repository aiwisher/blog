package chat

import "time"

// HealthzReq 无请求参数。
type HealthzReq struct{}

// HealthzResp 是健康检查响应。
type HealthzResp struct {
	Status string `json:"status" description:"健康状态：ok 或 error"`
	DB     string `json:"db,omitempty" description:"数据库连接状态，正常时为 ok"`
}

// MessageItem 是聊天历史消息的返回项。
type MessageItem struct {
	ID              int64  `json:"id" description:"消息 ID"`
	UserID          int64  `json:"user_id" description:"发送消息的用户 ID"`
	Username        string `json:"username" description:"发送消息的用户昵称"`
	Avatar          string `json:"avatar,omitempty" description:"发送消息的用户头像地址"`
	Content         string `json:"content" description:"消息正文"`
	ReplyToID       int64  `json:"reply_to_id,omitempty" description:"被引用消息的 ID"`
	ReplyToUsername string `json:"reply_to_username,omitempty" description:"被引用消息的发送者昵称"`
	ReplyToContent  string `json:"reply_to_content,omitempty" description:"被引用消息的内容快照"`
	IPRegion        string `json:"ip_region,omitempty" description:"发送者 IP 归属地"`
	CreatedAt       string `json:"created_at" description:"消息发送时间（RFC3339）"`
}

// GetMessagesReq 是历史消息查询参数。
type GetMessagesReq struct {
	BeforeID int64 `form:"before_id" description:"只返回 ID 小于该值的消息，用于翻页"`
	Limit    int   `form:"limit" description:"返回消息条数，默认 50"`
}

// GetMessagesResp 是历史消息响应。
type GetMessagesResp struct {
	Messages []MessageItem `json:"messages" description:"历史消息列表"`
	Limit    int           `json:"limit" description:"本次查询使用的条数上限"`
	HasMore  bool          `json:"has_more" description:"是否还有更多历史消息"`
}

// GetMeReq 无请求参数。
type GetMeReq struct{}

// GetMeResp 是当前登录用户聊天室状态。
type GetMeResp struct {
	ID              int64      `json:"id" description:"用户 ID"`
	Nickname        string     `json:"nickname" description:"用户昵称"`
	Role            int32      `json:"role" description:"用户角色：0 读者，1 管理员"`
	RealNameStatus  int8       `json:"real_name_status" description:"实名认证状态：0 未认证，1 已认证"`
	MutedUntil      *time.Time `json:"muted_until" description:"禁言截止时间，未禁言为 null"`
	BannedForever   bool       `json:"banned_forever" description:"是否被永久封禁"`
	BannedUntil     *time.Time `json:"banned_until" description:"封禁截止时间，未封禁或永久封禁为 null"`
	RequireRealName bool       `json:"require_real_name" description:"聊天室是否要求实名认证后才能发言"`
}

// RecallMessageReq 是撤回消息请求。
type RecallMessageReq struct {
	ID int64 `json:"-" description:"消息 ID（来自路径参数）"`
}

// RecallMessageResp 是撤回消息响应。
type RecallMessageResp struct {
	ID int64 `json:"id" description:"被撤回的消息 ID"`
}

// CreateReportReq 是举报消息的请求体。
type CreateReportReq struct {
	MessageID int64  `json:"message_id" binding:"required" description:"被举报的消息 ID"`
	Reason    string `json:"reason" binding:"required" description:"举报理由，2 到 200 个字"`
}

// CreateReportResp 是举报消息响应。
type CreateReportResp struct {
	ID int64 `json:"id" description:"新建举报工单的 ID"`
}

// LogoutReq 无请求参数。
type LogoutReq struct{}

// LogoutResp 是退出登录响应。
type LogoutResp struct{}

// MuteReq 是禁言用户的请求体。
type MuteReq struct {
	UserID  int64 `json:"user_id" binding:"required" description:"被禁言的用户 ID"`
	Minutes int   `json:"minutes" binding:"required" description:"禁言时长，单位分钟"`
}

// AdminMuteResp 是禁言用户响应。
type AdminMuteResp struct {
	UserID     int64  `json:"user_id" description:"被禁言的用户 ID"`
	Minutes    int    `json:"minutes" description:"禁言时长，单位分钟"`
	MutedUntil string `json:"muted_until" description:"禁言截止时间（RFC3339）"`
}

// KickReq 是踢用户下线的请求体。
type KickReq struct {
	UserID int64 `json:"user_id" binding:"required" description:"被踢下线的用户 ID"`
}

// AdminKickResp 是踢下线响应。
type AdminKickResp struct {
	UserID int64 `json:"user_id" description:"被踢下线的用户 ID"`
}

// BanReq 是封禁用户的请求体。
type BanReq struct {
	UserID    int64  `json:"user_id" binding:"required" description:"被封禁的用户 ID"`
	Hours     int    `json:"hours" description:"限时封禁时长，单位小时，永久封禁时忽略"`
	Permanent bool   `json:"permanent" description:"是否永久封禁"`
	Reason    string `json:"reason" description:"封禁原因"`
}

// AdminBanResp 是封禁用户响应。
type AdminBanResp struct {
	UserID        int64   `json:"user_id" description:"被封禁的用户 ID"`
	Permanent     bool    `json:"permanent" description:"是否永久封禁"`
	Hours         int     `json:"hours" description:"限时封禁时长，单位小时"`
	Reason        string  `json:"reason" description:"封禁原因"`
	BannedForever bool    `json:"banned_forever" description:"是否永久封禁标记"`
	BannedUntil   *string `json:"banned_until" description:"解封时间（RFC3339），永久封禁时为 null"`
}

// BannedUserItem 是后台黑名单条目。
type BannedUserItem struct {
	UserID        int64      `gorm:"column:user_id" json:"user_id" description:"被封禁的用户 ID"`
	Username      string     `gorm:"column:username" json:"username" description:"被封禁用户的昵称"`
	BannedForever bool       `gorm:"column:banned_forever" json:"banned_forever" description:"是否永久封禁"`
	BannedUntil   *time.Time `gorm:"column:banned_until" json:"banned_until" description:"限时封禁解封时间"`
	BannedAt      *time.Time `gorm:"column:banned_at" json:"banned_at" description:"封禁时间"`
	BanReason     string     `gorm:"column:ban_reason" json:"ban_reason" description:"封禁原因"`
}

// AdminBanListReq 是黑名单查询参数。
type AdminBanListReq struct {
	Limit int `form:"limit" description:"返回条目数上限，默认 100"`
}

// AdminBanListResp 是黑名单响应。
type AdminBanListResp struct {
	List  []BannedUserItem `json:"list" description:"黑名单用户列表"`
	Total int              `json:"total" description:"黑名单条目总数"`
}

// UnbanReq 是解除封禁的请求体。
type UnbanReq struct {
	UserID int64 `json:"user_id" binding:"required" description:"要解除封禁的用户 ID"`
}

// AdminUnbanResp 是解除封禁响应。
type AdminUnbanResp struct {
	UserID int64 `json:"user_id" description:"已解除封禁的用户 ID"`
}

// AdminDeleteMessageReq 是后台删除消息请求。
type AdminDeleteMessageReq struct {
	ID int64 `json:"-" description:"消息 ID（来自路径参数）"`
}

// AdminDeleteMessageResp 是后台删除消息响应。
type AdminDeleteMessageResp struct {
	ID int64 `json:"id" description:"被删除的消息 ID"`
}

// ReportItem 是管理端举报工单列表条目。
type ReportItem struct {
	ID              int64      `json:"id" description:"举报工单 ID"`
	MessageID       int64      `json:"message_id" description:"被举报的消息 ID"`
	ReporterID      int64      `json:"reporter_id" description:"举报人用户 ID"`
	Reason          string     `json:"reason" description:"举报理由"`
	Status          int8       `json:"status" description:"工单状态：0 待处理，1 已处理，2 已驳回"`
	HandledBy       *int64     `json:"handled_by" description:"处理该工单的管理员 ID"`
	HandledAt       *time.Time `json:"handled_at" description:"工单处理时间"`
	CreatedAt       time.Time  `json:"created_at" description:"举报创建时间"`
	MessageContent  string     `json:"message_content" description:"被举报消息的内容"`
	MessageUsername string     `json:"message_username" description:"被举报消息发送者的昵称"`
	MessageStatus   int8       `json:"message_status" description:"被举报消息状态：0 已删除，1 正常"`
	MessageUserID   int64      `json:"message_user_id" description:"被举报消息发送者的用户 ID"`
}

// AdminListReportsReq 是举报工单列表查询参数。
type AdminListReportsReq struct {
	Status string `form:"status" description:"工单状态筛选：空串表示全部，0 待处理，1 已处理，2 已驳回"`
	Limit  int    `form:"limit" description:"返回条目数上限，默认 50"`
}

// AdminListReportsResp 是举报工单列表响应。
type AdminListReportsResp struct {
	Reports []ReportItem `json:"reports" description:"举报工单列表"`
	Total   int          `json:"total" description:"举报工单总数"`
}

// HandleReportReq 是处理举报工单的请求体。
type HandleReportReq struct {
	ID      int64  `json:"-" description:"举报工单 ID（来自路径参数）"`
	Action  string `json:"action" binding:"required" description:"处置动作：delete 删除消息，mute 禁言，dismiss 驳回"`
	Minutes int    `json:"minutes" description:"禁言时长，单位分钟，仅 action=mute 时使用"`
}

// AdminHandleReportResp 是处理举报工单响应。
type AdminHandleReportResp struct {
	ReportID         int64   `json:"report_id" description:"被处理的举报工单 ID"`
	Action           string  `json:"action" description:"实际执行的处置动作"`
	DeletedMessageID int64   `json:"deleted_message_id" description:"被删除的消息 ID，未删除时为 0"`
	MutedUserID      int64   `json:"muted_user_id" description:"被禁言的用户 ID，未禁言时为 0"`
	MutedUntil       *string `json:"muted_until,omitempty" description:"禁言截止时间（RFC3339），未禁言时不返回"`
}

// AdminMessageItem 是后台消息管理列表条目。
type AdminMessageItem struct {
	ID        int64     `gorm:"column:id" json:"id" description:"消息 ID"`
	UserID    int64     `gorm:"column:user_id" json:"user_id" description:"发送消息的用户 ID"`
	Username  string    `gorm:"column:username" json:"username" description:"发送消息的用户昵称"`
	Content   string    `gorm:"column:content" json:"content" description:"消息正文"`
	Status    int8      `gorm:"column:status" json:"status" description:"消息状态：0 已删除，1 正常"`
	IPRegion  string    `gorm:"column:ip_region" json:"ip_region" description:"发送者 IP 归属地"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at" description:"消息发送时间"`
}

// AdminListMessagesReq 是后台消息列表查询参数。
type AdminListMessagesReq struct {
	Page     int    `form:"page" description:"页码，从 1 开始"`
	PageSize int    `form:"pageSize" description:"每页条数，默认 10，最大 100"`
	Keyword  string `form:"keyword" description:"消息内容或昵称搜索关键字"`
	Status   string `form:"status" description:"消息状态筛选：空串表示全部，0 已删除，1 正常"`
	UserID   int64  `form:"user_id" description:"按发送消息的用户 ID 筛选"`
}

// AdminListMessagesResp 是后台消息列表响应。
type AdminListMessagesResp struct {
	List     []AdminMessageItem `json:"list" description:"当前页消息列表"`
	Total    int64              `json:"total" description:"符合条件的消息总数"`
	Page     int                `json:"page" description:"当前页码"`
	PageSize int                `json:"pageSize" description:"每页条数"`
}

// AdminUserItem 是后台「全部用户」列表条目。
type AdminUserItem struct {
	UserID        int64      `gorm:"column:user_id" json:"user_id" description:"用户 ID"`
	Username      string     `gorm:"column:username" json:"username" description:"用户昵称"`
	Email         string     `gorm:"column:email" json:"email" description:"用户绑定邮箱"`
	Role          int32      `gorm:"column:role" json:"role" description:"用户角色：0 读者，1 管理员"`
	CreatedAt     time.Time  `gorm:"column:created_at" json:"created_at" description:"用户注册时间"`
	BannedForever bool       `gorm:"column:banned_forever" json:"banned_forever" description:"是否被永久封禁"`
	BannedUntil   *time.Time `gorm:"column:banned_until" json:"banned_until" description:"限时封禁解封时间"`
	BannedAt      *time.Time `gorm:"column:banned_at" json:"banned_at" description:"封禁时间"`
	BanReason     string     `gorm:"column:ban_reason" json:"ban_reason" description:"封禁原因"`
	MutedUntil    *time.Time `gorm:"column:muted_until" json:"muted_until" description:"禁言截止时间"`
}

// AdminListUsersReq 是后台用户列表查询参数。
type AdminListUsersReq struct {
	Page     int    `form:"page" description:"页码，从 1 开始"`
	PageSize int    `form:"pageSize" description:"每页条数，默认 10，最大 100"`
	Keyword  string `form:"keyword" description:"用户 ID、昵称或邮箱搜索关键字"`
	Status   string `form:"status" description:"用户状态筛选：空串表示全部，-1 全部，0 正常，1 禁言中，2 封禁中"`
}

// AdminListUsersResp 是后台用户列表响应。
type AdminListUsersResp struct {
	List     []AdminUserItem `json:"list" description:"当前页用户列表"`
	Total    int64           `json:"total" description:"符合条件的用户总数"`
	Page     int             `json:"page" description:"当前页码"`
	PageSize int             `json:"pageSize" description:"每页条数"`
}

// UserCommentItem 是后台查看用户最近评论的条目。
type UserCommentItem struct {
	ID           int64     `gorm:"column:id" json:"id" description:"评论 ID"`
	ArticleID    int64     `gorm:"column:article_id" json:"article_id" description:"评论所属文章 ID"`
	ArticleTitle string    `gorm:"column:article_title" json:"article_title" description:"评论所属文章标题"`
	Content      string    `gorm:"column:content" json:"content" description:"评论正文"`
	Status       int8      `gorm:"column:status" json:"status" description:"评论状态：0 待审核，1 已发布，2 已驳回"`
	AIStatus     int8      `gorm:"column:ai_status" json:"ai_status" description:"AI 审阅状态：0 待审阅，1 已审阅，2 存疑，3 审阅失败"`
	AIReason     string    `gorm:"column:ai_reason" json:"ai_reason" description:"AI 或人工审核理由"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at" description:"评论发布时间"`
}

// AdminUserCommentsReq 是用户评论查询参数。
type AdminUserCommentsReq struct {
	UserID int64 `form:"user_id" description:"目标用户 ID"`
	Limit  int   `form:"limit" description:"返回评论条数，默认 30，最大 100"`
}

// AdminUserCommentsResp 是用户评论响应。
type AdminUserCommentsResp struct {
	List  []UserCommentItem `json:"list" description:"用户最近评论列表"`
	Total int64             `json:"total" description:"用户评论总数"`
}

// OnlineUser 是后台在线用户列表条目（按用户聚合多条连接）。
type OnlineUser struct {
	UserID      int64      `json:"user_id" description:"在线用户 ID"`
	Username    string     `json:"username" description:"在线用户昵称"`
	Role        int32      `json:"role" description:"用户角色：0 读者，1 管理员"`
	Connections int        `json:"connections" description:"该用户当前 WebSocket 连接数"`
	ConnectedAt time.Time  `json:"connected_at" description:"首次连接时间"`
	MutedUntil  *time.Time `json:"muted_until" description:"禁言截止时间，未禁言为 null"`
}

// AdminOnlineUsersReq 无请求参数。
type AdminOnlineUsersReq struct{}

// AdminOnlineUsersResp 是在线用户响应。
type AdminOnlineUsersResp struct {
	List              []OnlineUser `json:"list" description:"在线用户列表"`
	Total             int          `json:"total" description:"在线用户总数"`
	OnlineCount       int          `json:"online_count" description:"按账号去重后的在线人数"`
	OnlineConnections int          `json:"online_connections" description:"在线 WebSocket 连接总数"`
}

// MutedUserItem 是后台禁言名单条目。
type MutedUserItem struct {
	UserID     int64      `gorm:"column:user_id" json:"user_id" description:"被禁言的用户 ID"`
	Username   string     `gorm:"column:username" json:"username" description:"被禁言用户的昵称"`
	MutedUntil *time.Time `gorm:"column:muted_until" json:"muted_until" description:"禁言截止时间"`
}

// AdminMutedListReq 是禁言名单查询参数。
type AdminMutedListReq struct {
	Limit int `form:"limit" description:"返回条目数上限，默认 100"`
}

// AdminMutedListResp 是禁言名单响应。
type AdminMutedListResp struct {
	List  []MutedUserItem `json:"list" description:"当前禁言中的用户列表"`
	Total int             `json:"total" description:"禁言用户总数"`
}

// UnmuteReq 是解除禁言的请求体。
type UnmuteReq struct {
	UserID int64 `json:"user_id" binding:"required" description:"要解除禁言的用户 ID"`
}

// AdminUnmuteResp 是解除禁言响应。
type AdminUnmuteResp struct {
	UserID int64 `json:"user_id" description:"已解除禁言的用户 ID"`
}

// AdminChatSettingsReq 无请求参数。
type AdminChatSettingsReq struct{}

// AdminChatSettingsResp 是聊天室全局设置响应。
type AdminChatSettingsResp struct {
	GlobalMuted bool      `json:"global_muted" description:"是否开启全员禁言"`
	UpdatedBy   int64     `json:"updated_by" description:"最后操作的管理员用户 ID"`
	UpdatedAt   time.Time `json:"updated_at" description:"最后更新时间"`
}

// GlobalMuteReq 是切换全员禁言的请求体。
type GlobalMuteReq struct {
	Enabled *bool `json:"enabled" binding:"required" description:"是否开启全员禁言"`
}

// AdminChatStatsReq 无请求参数。
type AdminChatStatsReq struct{}

// AdminChatStatsResp 是后台聊天室概览统计响应。
type AdminChatStatsResp struct {
	OnlineCount       int   `json:"online_count" description:"按账号去重后的在线人数"`
	OnlineConnections int   `json:"online_connections" description:"在线 WebSocket 连接总数"`
	TotalMessages     int64 `json:"total_messages" description:"聊天消息总数"`
	TodayMessages     int64 `json:"today_messages" description:"今日新增聊天消息数"`
	NormalMessages    int64 `json:"normal_messages" description:"正常状态的聊天消息数"`
	DeletedMessages   int64 `json:"deleted_messages" description:"已删除的聊天消息数"`
	TotalReports      int64 `json:"total_reports" description:"举报工单总数"`
	PendingReports    int64 `json:"pending_reports" description:"待处理的举报工单数"`
	MutedUsers        int64 `json:"muted_users" description:"当前禁言中的用户数"`
	BannedUsers       int64 `json:"banned_users" description:"当前封禁中的用户数"`
}

// ErrorResp 是聊天室接口兜底错误响应。
type ErrorResp struct {
	Code int    `json:"code" description:"错误业务码或 HTTP 状态码"`
	Msg  string `json:"msg" description:"错误提示信息"`
}

// WSErrorResp 是 WebSocket 升级前错误响应。
type WSErrorResp struct {
	Error string `json:"error" description:"WebSocket 连接错误提示"`
}

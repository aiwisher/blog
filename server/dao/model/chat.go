package model

import "time"

const (
	TableNameChatMessage       = "chat_messages"
	TableNameChatUserState     = "chat_user_states"
	TableNameChatReport        = "chat_reports"
	TableNameChatAuditLog      = "chat_audit_logs"
	TableNameChatModerationLog = "chat_moderation_logs"
	TableNameChatSetting       = "chat_settings"
)

const (
	ChatMessageStatusDeleted int8 = 0
	ChatMessageStatusNormal  int8 = 1
)

const (
	ChatReportStatusPending   int8 = 0
	ChatReportStatusHandled   int8 = 1
	ChatReportStatusDismissed int8 = 2
)

// ChatMessage 公共聊天室消息表。id 全局递增，兼作断线重连的补发游标。
type ChatMessage struct {
	ID          int64     `gorm:"column:id;type:bigint;primaryKey;autoIncrement;index:idx_chat_status_id,priority:2;comment:消息ID" json:"id"`
	UserID      int64     `gorm:"column:user_id;type:bigint;not null;uniqueIndex:uk_chat_user_client,priority:1;comment:发送用户ID" json:"user_id"`
	ClientMsgID *string   `gorm:"column:client_msg_id;type:varchar(64);uniqueIndex:uk_chat_user_client,priority:2;comment:客户端消息ID（重发去重）" json:"client_msg_id,omitempty"`
	Content     string    `gorm:"column:content;type:varchar(500);not null;comment:消息内容（纯文本）" json:"content"`
	Status      int8      `gorm:"column:status;type:tinyint;not null;default:1;index:idx_chat_status_id,priority:1;comment:1正常 0已删除/屏蔽/已撤回" json:"status"`
	ReplyToID   int64     `gorm:"column:reply_to_id;type:bigint;not null;default:0;index:idx_chat_reply_to;comment:引用的消息ID" json:"reply_to_id"`
	ReplyToUser string    `gorm:"column:reply_to_username;type:varchar(64);not null;default:'';comment:被引用消息发送者昵称快照" json:"reply_to_username"`
	ReplyToText string    `gorm:"column:reply_to_content;type:varchar(500);not null;default:'';comment:被引用消息内容快照" json:"reply_to_content"`
	IPRegion    string    `gorm:"column:ip_region;type:varchar(32);not null;default:'';comment:IP归属地（地区级）" json:"ip_region"`
	CreatedAt   time.Time `gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:发送时间" json:"created_at"`
}

func (*ChatMessage) TableName() string {
	return TableNameChatMessage
}

// ChatUserState 是聊天室对用户状态的扩展，不改动博客已有 user 表结构。
type ChatUserState struct {
	UserID         int64      `gorm:"column:user_id;type:bigint;primaryKey;comment:用户ID" json:"user_id"`
	RealNameStatus int8       `gorm:"column:real_name_status;type:tinyint;not null;default:0;comment:0未实名 1已实名" json:"real_name_status"`
	PhoneMasked    *string    `gorm:"column:phone_masked;type:varchar(20);comment:脱敏手机号" json:"phone_masked,omitempty"`
	IPRegion       string     `gorm:"column:ip_region;type:varchar(32);not null;default:'';comment:最近IP归属地（地区级）" json:"ip_region"`
	MutedUntil     *time.Time `gorm:"column:muted_until;type:datetime;comment:禁言截止时间" json:"muted_until"`
	BannedForever  bool       `gorm:"column:banned_forever;type:tinyint(1);not null;default:0;comment:是否永久封禁" json:"banned_forever"`
	BannedUntil    *time.Time `gorm:"column:banned_until;type:datetime;comment:封禁截止时间" json:"banned_until"`
	BannedAt       *time.Time `gorm:"column:banned_at;type:datetime;comment:封禁时间" json:"banned_at"`
	BanReason      string     `gorm:"column:ban_reason;type:varchar(200);not null;default:'';comment:封禁原因" json:"ban_reason"`
	TokenVersion   int        `gorm:"column:token_version;type:int;not null;default:0;comment:改密/登出/封禁时+1，使旧JWT失效" json:"token_version"`
	DeletedAt      *time.Time `gorm:"column:deleted_at;type:datetime;comment:注销时间" json:"deleted_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:更新时间" json:"updated_at"`
}

func (*ChatUserState) TableName() string {
	return TableNameChatUserState
}

// ChatReport 举报工单表，(reporter_id, message_id) 唯一约束防重复举报。
type ChatReport struct {
	ID         int64      `gorm:"column:id;type:bigint;primaryKey;autoIncrement;comment:工单ID" json:"id"`
	MessageID  int64      `gorm:"column:message_id;type:bigint;not null;uniqueIndex:uk_chat_report_reporter_msg,priority:2;comment:被举报消息ID" json:"message_id"`
	ReporterID int64      `gorm:"column:reporter_id;type:bigint;not null;uniqueIndex:uk_chat_report_reporter_msg,priority:1;comment:举报人ID" json:"reporter_id"`
	Reason     string     `gorm:"column:reason;type:varchar(200);not null;comment:举报理由" json:"reason"`
	Status     int8       `gorm:"column:status;type:tinyint;not null;default:0;index:idx_chat_report_status;comment:0待处理 1已处置 2驳回" json:"status"`
	HandledBy  *int64     `gorm:"column:handled_by;type:bigint;comment:处置管理员ID" json:"handled_by"`
	HandledAt  *time.Time `gorm:"column:handled_at;type:datetime;comment:处置时间" json:"handled_at"`
	CreatedAt  time.Time  `gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间" json:"created_at"`
}

func (*ChatReport) TableName() string {
	return TableNameChatReport
}

// ChatAuditLog 管理/登录审计日志，留存不少于 6 个月，禁止写入密码和完整 token。
type ChatAuditLog struct {
	ID         int64     `gorm:"column:id;type:bigint;primaryKey;autoIncrement;comment:日志ID" json:"id"`
	ActorID    int64     `gorm:"column:actor_id;type:bigint;not null;index:idx_chat_audit_actor;comment:操作人ID" json:"actor_id"`
	Action     string    `gorm:"column:action;type:varchar(32);not null;comment:动作：login/register/logout/mute/kick/ban/delete_msg/handle_report" json:"action"`
	TargetType string    `gorm:"column:target_type;type:varchar(16);comment:目标类型" json:"target_type"`
	TargetID   *int64    `gorm:"column:target_id;type:bigint;comment:目标ID" json:"target_id"`
	Detail     string    `gorm:"column:detail;type:json;comment:操作详情（脱敏）" json:"detail"`
	IP         string    `gorm:"column:ip;type:varchar(64);comment:操作IP" json:"ip"`
	CreatedAt  time.Time `gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP;index:idx_chat_audit_created;comment:操作时间" json:"created_at"`
}

func (*ChatAuditLog) TableName() string {
	return TableNameChatAuditLog
}

// ChatModerationLog 内容审核与处置记录。
type ChatModerationLog struct {
	ID        int64     `gorm:"column:id;type:bigint;primaryKey;autoIncrement;comment:记录ID" json:"id"`
	UserID    int64     `gorm:"column:user_id;type:bigint;not null;comment:相关用户ID" json:"user_id"`
	MessageID *int64    `gorm:"column:message_id;type:bigint;comment:相关消息ID" json:"message_id"`
	Source    string    `gorm:"column:source;type:varchar(16);not null;comment:来源：keyword/api/manual/report" json:"source"`
	Action    string    `gorm:"column:action;type:varchar(16);not null;comment:动作：block/replace/delete/mute" json:"action"`
	Detail    string    `gorm:"column:detail;type:varchar(255);not null;default:'';comment:处置说明" json:"detail"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间" json:"created_at"`
}

func (*ChatModerationLog) TableName() string {
	return TableNameChatModerationLog
}

// ChatSetting 聊天室全局设置，固定使用 id=1 的单行记录，持久化重启不丢失。
type ChatSetting struct {
	ID          int       `gorm:"column:id;type:int;primaryKey;comment:设置ID（固定为1）" json:"id"`
	GlobalMuted bool      `gorm:"column:global_muted;type:tinyint(1);not null;default:0;comment:是否开启全员禁言" json:"global_muted"`
	UpdatedBy   int64     `gorm:"column:updated_by;type:bigint;not null;default:0;comment:最后操作管理员ID" json:"updated_by"`
	UpdatedAt   time.Time `gorm:"column:updated_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:更新时间" json:"updated_at"`
}

func (*ChatSetting) TableName() string {
	return TableNameChatSetting
}

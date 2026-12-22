package model

import "time"

const (
	TableNameCyberDebate        = "cyber_debates"
	TableNameCyberDebateMessage = "cyber_debate_messages"
	CyberDebateStatusDraft      = "draft"
	CyberDebateStatusRunning    = "running"
	CyberDebateStatusCompleted  = "completed"
	CyberDebateStatusFailed     = "failed"
	CyberDebateStatusStopped    = "stopped"
	CyberDebateFormatStandard   = "standard"
	CyberDebateFormatQuick      = "quick"
)

// CyberDebate 赛博斗蛐蛐的一场比赛记录。
type CyberDebate struct {
	ID         string                `gorm:"column:id;type:varchar(32);primaryKey;comment:比赛ID" json:"id"`
	UserID     int64                 `gorm:"column:user_id;type:bigint;not null;index:idx_cyber_debates_user,priority:1;comment:创建用户ID" json:"-"`
	IsOwner    bool                  `gorm:"-" json:"is_owner,omitempty"`
	Motion     string                `gorm:"column:motion;type:varchar(300);not null;comment:辩题" json:"motion"`
	ProStance  string                `gorm:"column:pro_stance;type:varchar(300);not null;comment:正方立场" json:"pro_stance"`
	ConStance  string                `gorm:"column:con_stance;type:varchar(300);not null;comment:反方立场" json:"con_stance"`
	Format     string                `gorm:"column:format;type:varchar(16);not null;default:standard;comment:赛制 standard/quick" json:"format"`
	Status     string                `gorm:"column:status;type:varchar(16);not null;default:draft;index:idx_cyber_debates_status,priority:1;comment:状态 draft/running/completed/failed/stopped" json:"status"`
	Stage      string                `gorm:"column:stage;type:varchar(64);not null;default:'';comment:当前环节" json:"stage"`
	ResultJSON string                `gorm:"column:result_json;type:text;comment:评委结果JSON" json:"-"`
	Result     *CyberDebateVerdict   `gorm:"-" json:"result,omitempty"`
	CreatedAt  time.Time             `gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP;index:idx_cyber_debates_created,priority:1;comment:创建时间" json:"created_at"`
	StartedAt  *time.Time            `gorm:"column:started_at;type:datetime;comment:开始时间" json:"started_at,omitempty"`
	FinishedAt *time.Time            `gorm:"column:finished_at;type:datetime;comment:结束时间" json:"finished_at,omitempty"`
	Messages   *[]CyberDebateMessage `gorm:"-" json:"messages,omitempty"`
}

func (*CyberDebate) TableName() string {
	return TableNameCyberDebate
}

// CyberDebateMessage 辩论过程中的一条完整消息，流式临时消息不落库。
type CyberDebateMessage struct {
	ID        int64     `gorm:"column:id;type:bigint;primaryKey;autoIncrement;comment:消息ID" json:"id"`
	DebateID  string    `gorm:"column:debate_id;type:varchar(32);not null;index:idx_cyber_messages_debate,priority:1;comment:所属比赛ID" json:"debate_id"`
	Role      string    `gorm:"column:role;type:varchar(16);not null;comment:角色 host/debater/judge" json:"role"`
	Side      string    `gorm:"column:side;type:varchar(16);not null;comment:立场 pro/con/neutral" json:"side"`
	Speaker   string    `gorm:"column:speaker;type:varchar(16);not null;comment:头衔" json:"speaker"`
	Content   string    `gorm:"column:content;type:text;not null;comment:消息正文" json:"content"`
	Stage     string    `gorm:"column:stage;type:varchar(64);not null;default:'';comment:所属环节" json:"stage"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime;not null;default:CURRENT_TIMESTAMP;comment:创建时间" json:"created_at"`
}

func (*CyberDebateMessage) TableName() string {
	return TableNameCyberDebateMessage
}

// CyberDebateVerdict 是 AI 评委的最终裁决结果。
type CyberDebateVerdict struct {
	Winner      string `json:"winner"`
	ProScore    int    `json:"pro_score"`
	ConScore    int    `json:"con_score"`
	BestDebater string `json:"best_debater"`
	Reason      string `json:"reason"`
	Summary     string `json:"summary"`
}

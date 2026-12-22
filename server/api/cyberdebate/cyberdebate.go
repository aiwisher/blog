package cyberdebate

import "time"

// CreateCyberDebateReq 是创建赛博斗蛐蛐比赛的请求体。
type CreateCyberDebateReq struct {
	Motion    string `json:"motion" description:"辩论赛辩题"`
	ProStance string `json:"pro_stance" description:"正方立场"`
	ConStance string `json:"con_stance" description:"反方立场"`
	Format    string `json:"format" description:"赛制：standard 经典 4v4，quick 快速 2v2"`
}

// CyberDebateVerdict 是 AI 评委的最终裁决结果。
type CyberDebateVerdict struct {
	Winner      string `json:"winner" description:"获胜方：pro 正方或 con 反方"`
	ProScore    int    `json:"pro_score" description:"正方得分"`
	ConScore    int    `json:"con_score" description:"反方得分"`
	BestDebater string `json:"best_debater" description:"最佳辩手名称"`
	Reason      string `json:"reason" description:"裁决理由"`
	Summary     string `json:"summary" description:"比赛总结"`
}

// CyberDebateMessage 是辩论过程中的一条完整消息。
type CyberDebateMessage struct {
	ID        int64     `json:"id" description:"消息 ID"`
	DebateID  string    `json:"debate_id" description:"所属比赛 ID"`
	Role      string    `json:"role" description:"发言角色：host 主持人，debater 辩手，judge 评委"`
	Side      string    `json:"side" description:"立场：pro 正方，con 反方，neutral 中立"`
	Speaker   string    `json:"speaker" description:"发言人头衔"`
	Content   string    `json:"content" description:"消息正文"`
	Stage     string    `json:"stage" description:"所属比赛环节"`
	CreatedAt time.Time `json:"created_at" description:"消息创建时间"`
}

// CyberDebateItem 是一场比赛的响应结构。
type CyberDebateItem struct {
	ID         string                `json:"id" description:"比赛 ID"`
	IsOwner    bool                  `json:"is_owner,omitempty" description:"当前查看者是否为比赛创建者"`
	Motion     string                `json:"motion" description:"辩论赛辩题"`
	ProStance  string                `json:"pro_stance" description:"正方立场"`
	ConStance  string                `json:"con_stance" description:"反方立场"`
	Format     string                `json:"format" description:"赛制：standard 或 quick"`
	Status     string                `json:"status" description:"比赛状态：draft/running/completed/failed/stopped"`
	Stage      string                `json:"stage" description:"当前比赛环节"`
	Result     *CyberDebateVerdict   `json:"result,omitempty" description:"评委裁决结果"`
	CreatedAt  time.Time             `json:"created_at" description:"比赛创建时间"`
	StartedAt  *time.Time            `json:"started_at,omitempty" description:"比赛开始时间"`
	FinishedAt *time.Time            `json:"finished_at,omitempty" description:"比赛结束时间"`
	Messages   *[]CyberDebateMessage `json:"messages,omitempty" description:"比赛消息列表（仅详情接口返回）"`
}

// ListCyberDebatesReq 是比赛列表查询参数。
type ListCyberDebatesReq struct {
	Limit int `form:"limit" description:"返回比赛条数上限，默认 50，最大 100"`
}

// ListCyberDebatesResp 是比赛列表响应。
type ListCyberDebatesResp struct {
	List []CyberDebateItem `json:"List" description:"比赛列表"`
}

// CreateCyberDebateResp 是创建比赛响应。
type CreateCyberDebateResp = CyberDebateItem

// GetCyberDebateReq 是比赛详情请求。
type GetCyberDebateReq struct {
	ID string `json:"-" description:"比赛 ID（来自路径参数）"`
}

// GetCyberDebateResp 是比赛详情响应。
type GetCyberDebateResp = CyberDebateItem

// StartCyberDebateReq 是开始比赛请求。
type StartCyberDebateReq struct {
	ID string `json:"-" description:"比赛 ID（来自路径参数）"`
}

// StartCyberDebateResp 是开始比赛响应。
type StartCyberDebateResp struct {
	ID     string `json:"id" description:"比赛 ID"`
	Status string `json:"status" description:"比赛状态，开始后为 running"`
}

// StopCyberDebateReq 是停止比赛请求。
type StopCyberDebateReq struct {
	ID string `json:"-" description:"比赛 ID（来自路径参数）"`
}

// StopCyberDebateResp 是停止比赛响应。
type StopCyberDebateResp struct {
	ID     string `json:"id" description:"比赛 ID"`
	Status string `json:"status" description:"停止阶段状态，固定为 stopping"`
}

// DeleteCyberDebateReq 是删除比赛请求。
type DeleteCyberDebateReq struct {
	ID string `json:"-" description:"比赛 ID（来自路径参数）"`
}

// DeleteCyberDebateResp 是删除比赛响应。
type DeleteCyberDebateResp struct{}

// CyberDebateEventsReq 是比赛实时事件流请求。
type CyberDebateEventsReq struct {
	ID string `json:"-" description:"比赛 ID（来自路径参数）"`
}

// ErrorResp 是赛博斗蛐蛐接口兜底错误响应。
type ErrorResp struct {
	Code int    `json:"code" description:"错误业务码或 HTTP 状态码"`
	Msg  string `json:"msg" description:"错误提示信息"`
}

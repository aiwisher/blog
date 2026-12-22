package comment

import "time"

// GetCommentsReq 是评论列表接口的查询参数。
type GetCommentsReq struct {
	ArticleId int `form:"articleId" description:"文章 ID"`
	Page      int `form:"page" description:"页码，从 1 开始"`
	PageSize  int `form:"pageSize" description:"每页条数，默认 20，最大 50"`
}

// CommentItem 是评论列表中的单条评论。
type CommentItem struct {
	ID        int64     `json:"id" description:"评论 ID"`
	ArticleID int64     `json:"article_id" description:"所属文章 ID"`
	UserID    int64     `json:"user_id" description:"评论用户 ID"`
	Nickname  string    `json:"nickname" description:"评论用户昵称"`
	Avatar    string    `json:"avatar" description:"评论用户头像地址"`
	Content   string    `json:"content" description:"评论正文"`
	CreatedAt time.Time `json:"created_at" description:"评论发布时间"`
}

// CommentListResp 是评论列表接口的响应数据。
type CommentListResp struct {
	List  []CommentItem `json:"list" description:"当前页评论列表"`
	Total int           `json:"total" description:"符合条件的评论总数"`
}

// CreateCommentReq 是发表评论的请求体。
type CreateCommentReq struct {
	ArticleId int64  `json:"article_id" description:"所属文章 ID"`
	Content   string `json:"content" description:"评论正文内容"`
}

// CreateCommentResp 是发表评论响应。
type CreateCommentResp struct {
	ID     int64 `json:"id" description:"新评论 ID"`
	Status int8  `json:"status" description:"评论状态：0 待审核，1 已发布，2 已驳回"`
}

// DeleteCommentReq 是删除评论请求。
type DeleteCommentReq struct {
	ID int64 `json:"-" description:"评论 ID（来自路径参数）"`
}

// DeleteCommentResp 是删除评论响应。
type DeleteCommentResp struct{}

// AdminCommentListReq 是后台评论列表接口的查询参数。
type AdminCommentListReq struct {
	Page     int    `form:"page" description:"页码，从 1 开始"`
	PageSize int    `form:"pageSize" description:"每页条数，最大 10"`
	Keyword  string `form:"keyword" description:"搜索关键字：评论内容、昵称或评论用户账号"`
	Status   string `form:"status" description:"评论状态筛选：空串表示全部，0 待审核，1 已发布，2 已驳回"`
	AIStatus string `form:"ai_status" description:"AI 审阅状态筛选：空串表示全部，0 待审阅，1 已审阅，2 存疑，3 审阅失败"`
}

// AdminCommentItem 是后台评论列表中的单条评论。
type AdminCommentItem struct {
	ID           int64      `json:"id" description:"评论 ID"`
	ArticleID    int64      `json:"article_id" description:"所属文章 ID"`
	ArticleTitle string     `json:"article_title" description:"所属文章标题"`
	UserID       int64      `json:"user_id" description:"评论用户 ID"`
	Account      string     `json:"account" description:"评论用户账号（用户 ID 字符串）"`
	Nickname     string     `json:"nickname" description:"评论用户昵称"`
	Content      string     `json:"content" description:"评论正文"`
	Status       int8       `json:"status" description:"评论状态：0 待审核，1 已发布，2 已驳回"`
	AIStatus     int8       `json:"ai_status" description:"AI 审阅状态：0 待审阅，1 已审阅，2 存疑，3 审阅失败"`
	AIReason     string     `json:"ai_reason" description:"AI 或人工审核理由"`
	AIReviewedAt *time.Time `json:"ai_reviewed_at" description:"最近一次 AI 审阅时间"`
	CreatedAt    time.Time  `json:"created_at" description:"评论发布时间"`
}

// AdminCommentListResp 是后台评论列表接口的响应数据。
type AdminCommentListResp struct {
	List  []AdminCommentItem `json:"list" description:"当前页评论列表"`
	Total int                `json:"total" description:"符合条件的评论总数"`
}

// AdminCommentStatsReq 无请求参数。
type AdminCommentStatsReq struct{}

// AdminCommentStatsResp 是后台评论审阅统计响应。
type AdminCommentStatsResp struct {
	Pending       int64  `json:"pending" description:"待人工处理的评论数（待审阅 + 存疑 + 审阅失败）"`
	Doubtful      int64  `json:"doubtful" description:"AI 审阅存疑的评论数"`
	ReviewFailed  int64  `json:"review_failed" description:"AI 审阅失败的评论数"`
	ReviewedTotal int64  `json:"reviewed_total" description:"已被 AI 审阅过的评论总数"`
	Passed        int64  `json:"passed" description:"已发布的评论数"`
	Rejected      int64  `json:"rejected" description:"已驳回的评论数"`
	AIMode        string `json:"ai_mode" description:"当前 AI 审阅模式：mock 或 deepseek"`
}

// AdminCommentStatusReq 是人工审核评论的请求体。
type AdminCommentStatusReq struct {
	ID     int64   `json:"-" description:"评论 ID（来自路径参数）"`
	Status int8    `json:"status" binding:"required" description:"目标状态：1 通过，2 驳回"`
	Reason *string `json:"reason" description:"自定义审核理由，为空时沿用原审核理由或使用默认说明"`
}

// AdminCommentStatusResp 是人工审核评论响应。
type AdminCommentStatusResp struct {
	ID     int64 `json:"id" description:"评论 ID"`
	Status int8  `json:"status" description:"审核后的评论状态"`
}

// AdminCommentReasonReq 是修改审核理由的请求体。
type AdminCommentReasonReq struct {
	ID     int64  `json:"-" description:"评论 ID（来自路径参数）"`
	Reason string `json:"reason" description:"新的审核理由"`
}

// AdminCommentReasonResp 是修改审核理由响应。
type AdminCommentReasonResp struct {
	ID     int64  `json:"id" description:"评论 ID"`
	Reason string `json:"reason" description:"保存后的审核理由"`
}

// AdminCommentBatchReq 是批量操作评论的请求体。
type AdminCommentBatchReq struct {
	IDs    []int64 `json:"ids" binding:"required" description:"待操作评论 ID 列表，最多 100 条"`
	Action string  `json:"action" binding:"required" description:"批量操作类型：approve 通过，reject 驳回，delete 删除"`
	Reason *string `json:"reason" description:"批量审核理由，为空时沿用每条评论原审核理由"`
}

// AdminCommentBatchResp 是批量操作评论响应。
type AdminCommentBatchResp struct {
	Count  int64 `json:"count" description:"实际操作的评论条数"`
	Status int8  `json:"status,omitempty" description:"批量审核后的目标状态（仅通过/驳回时返回）"`
}

// AdminCommentReReviewPendingReq 无请求参数。
type AdminCommentReReviewPendingReq struct{}

// AdminCommentReReviewPendingResp 是批量重新提交审阅响应。
type AdminCommentReReviewPendingResp struct {
	Count int     `json:"count" description:"提交重新审阅的评论数量"`
	IDs   []int64 `json:"ids" description:"提交重新审阅的评论 ID 列表"`
}

// AdminCommentReReviewReq 是重新审阅评论的请求体。
type AdminCommentReReviewReq struct {
	ID   int64  `json:"-" description:"评论 ID（来自路径参数）"`
	Mode string `json:"mode" description:"审阅方式：ai 重新 AI 审阅，manual 转入人工审阅"`
}

// AdminCommentReReviewResp 是重新审阅评论响应。
type AdminCommentReReviewResp struct {
	ID   int64  `json:"id" description:"评论 ID"`
	Mode string `json:"mode" description:"实际执行的审阅方式"`
}

// AdminCommentDeleteReq 是后台删除评论请求。
type AdminCommentDeleteReq struct {
	ID int64 `json:"-" description:"评论 ID（来自路径参数）"`
}

// AdminCommentDeleteResp 是后台删除评论响应。
type AdminCommentDeleteResp struct{}

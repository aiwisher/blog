package admin

import (
	"blog/ai"
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"blog/worker"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// manualReviewReason 是管理员人工处理评论时写入 ai_reason 的前缀。
const manualReviewReason = "管理员人工审核"

const maxAIReasonRunes = 500

// commentManagement 是后台评论管理接口的处理器集合。
type commentManagement struct{}

// CommentManagement 是导出的单例，供 main.go 注册路由时引用。
var CommentManagement commentManagement

func init() {
	CommentManagement = commentManagement{}
}

// Index 分页查询所有用户的评论，支持按评论内容或评论用户昵称模糊搜索，
// 并可按评论状态、AI 审阅状态筛选。
//
// 接口契约：
//
//	GET /admin/comment/list?page=1&pageSize=10&keyword=go&status=0&ai_status=2
//	响应 data：{"list":[{id,article_id,article_title,user_id,account,nickname,content,status,ai_status,ai_reason,ai_reviewed_at,created_at}],"total":总条数}
func (r commentManagement) Index(c *gin.Context) {
	type Req struct {
		Page     int    `form:"page"`
		PageSize int    `form:"pageSize"`
		Keyword  string `form:"keyword"`
	}
	type Item struct {
		ID           int64      `json:"id"`
		ArticleID    int64      `json:"article_id"`
		ArticleTitle string     `json:"article_title"`
		UserID       int64      `json:"user_id"`
		Account      string     `json:"account"`
		Nickname     string     `json:"nickname"`
		Content      string     `json:"content"`
		Status       int8       `json:"status"`
		AIStatus     int8       `json:"ai_status"`
		AIReason     string     `json:"ai_reason"`
		AIReviewedAt *time.Time `json:"ai_reviewed_at"`
		CreatedAt    time.Time  `json:"created_at"`
	}
	type Resp struct {
		List  []Item `json:"list"`
		Total int    `json:"total"`
	}

	var req Req
	if err := c.ShouldBindQuery(&req); err != nil {
		helper.Error(c, 1, "查询参数格式不正确")
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 10 {
		req.PageSize = 10
	}

	// 评论表只存 user_id 和 article_id，用户昵称与文章标题通过关联查询补全。
	query := dao.Db.Table(model.TableNameComment + " AS c").
		Joins("JOIN `user` AS u ON u.id = c.user_id").
		Joins("LEFT JOIN article AS a ON a.id = c.article_id")

	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		// user_id 就是注册时生成的十位数字账号，昵称可随时修改，按账号搜索才能准确定位用户。
		query = query.Where("(c.content LIKE ? OR u.nickname LIKE ? OR CAST(c.user_id AS CHAR) LIKE ?)", like, like, like)
	}
	if statusRaw := strings.TrimSpace(c.Query("status")); statusRaw != "" {
		status, err := strconv.Atoi(statusRaw)
		if err != nil || status < int(model.CommentStatusPending) || status > int(model.CommentStatusRejected) {
			helper.Error(c, 1, "评论状态不合法")
			return
		}
		query = query.Where("c.status = ?", status)
	}
	if aiStatusRaw := strings.TrimSpace(c.Query("ai_status")); aiStatusRaw != "" {
		aiStatus, err := strconv.Atoi(aiStatusRaw)
		if err != nil || aiStatus < int(model.CommentAIStatusPending) || aiStatus > int(model.CommentAIStatusFailed) {
			helper.Error(c, 1, "AI 审阅状态不合法")
			return
		}
		query = query.Where("c.ai_status = ?", aiStatus)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Printf("统计后台评论总数失败: %v", err)
		helper.Error(c, 1, "获取评论列表失败，请稍后重试")
		return
	}

	list := make([]Item, 0)
	offset := (req.Page - 1) * req.PageSize
	if err := query.
		Select("c.id, c.article_id, COALESCE(a.title, '') AS article_title, c.user_id, CAST(c.user_id AS CHAR) AS account, u.nickname, c.content, " +
			"c.status, c.ai_status, c.ai_reason, c.ai_reviewed_at, c.created_at").
		Order("c.id DESC").
		Limit(req.PageSize).
		Offset(offset).
		Scan(&list).Error; err != nil {
		log.Printf("查询后台评论列表失败: %v", err)
		helper.Error(c, 1, "获取评论列表失败，请稍后重试")
		return
	}

	helper.Success(c, Resp{List: list, Total: int(total)}, "获取评论列表成功")
}

// Stats 返回评论审阅概览：
//   - pending / doubtful / review_failed 是当前待人工处理的三种状态（status=0）；
//   - reviewed_total / passed / rejected 是全部评论的审核结果统计：
//     reviewed_total = 已被 AI 审阅过的评论数（ai_status 非待审阅）；
//     passed = 已发布评论数；rejected = 已驳回评论数。
//
// 接口契约：
//
//	GET /admin/comment/review/stats
//	响应 data：{pending,doubtful,review_failed,reviewed_total,passed,rejected,ai_mode}
func (r commentManagement) Stats(c *gin.Context) {
	var pending, doubtful, failed, reviewedTotal, passed, rejected int64
	if err := dao.Db.Model(&model.Comment{}).
		Where("status = ? AND ai_status = ?", model.CommentStatusPending, model.CommentAIStatusPending).
		Count(&pending).Error; err != nil {
		helper.Error(c, 1, "获取审阅统计失败")
		return
	}
	if err := dao.Db.Model(&model.Comment{}).
		Where("status = ? AND ai_status = ?", model.CommentStatusPending, model.CommentAIStatusDoubtful).
		Count(&doubtful).Error; err != nil {
		helper.Error(c, 1, "获取审阅统计失败")
		return
	}
	if err := dao.Db.Model(&model.Comment{}).
		Where("status = ? AND ai_status = ?", model.CommentStatusPending, model.CommentAIStatusFailed).
		Count(&failed).Error; err != nil {
		helper.Error(c, 1, "获取审阅统计失败")
		return
	}
	if err := dao.Db.Model(&model.Comment{}).
		Where("ai_status IN ?", []int8{model.CommentAIStatusReviewed, model.CommentAIStatusDoubtful, model.CommentAIStatusFailed}).
		Count(&reviewedTotal).Error; err != nil {
		helper.Error(c, 1, "获取审阅统计失败")
		return
	}
	if err := dao.Db.Model(&model.Comment{}).
		Where("status = ?", model.CommentStatusPublished).
		Count(&passed).Error; err != nil {
		helper.Error(c, 1, "获取审阅统计失败")
		return
	}
	if err := dao.Db.Model(&model.Comment{}).
		Where("status = ?", model.CommentStatusRejected).
		Count(&rejected).Error; err != nil {
		helper.Error(c, 1, "获取审阅统计失败")
		return
	}

	mode := "deepseek"
	if ai.LoadSettings().UseMock() {
		mode = "mock"
	}
	helper.Success(c, gin.H{
		"pending":        pending,
		"doubtful":       doubtful,
		"review_failed":  failed,
		"reviewed_total": reviewedTotal,
		"passed":         passed,
		"rejected":       rejected,
		"ai_mode":        mode,
	}, "获取审阅统计成功")
}

// UpdateStatus 人工审核评论：通过（status=1）或驳回（status=2），可同时自定义审核理由。
//
// 接口契约：
//
//	PUT /admin/comment/:id/status  {"status":1,"reason":"可选的自定义审核理由"}
func (r commentManagement) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "评论 ID 不合法")
		return
	}

	var req struct {
		Status int8    `json:"status" binding:"required"`
		Reason *string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil ||
		(req.Status != model.CommentStatusPublished && req.Status != model.CommentStatusRejected) {
		helper.Error(c, 1, "评论状态不合法")
		return
	}
	customReason := ""
	if req.Reason != nil {
		var msg string
		customReason, msg = normalizeReviewReason(*req.Reason)
		if msg != "" {
			helper.Error(c, 1, msg)
			return
		}
	}

	var comment model.Comment
	if err := dao.Db.Select("id, ai_reason").First(&comment, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "评论不存在")
			return
		}
		helper.Error(c, 1, "获取评论失败，请稍后重试")
		return
	}

	// 人工通过/驳回后统一标记为已审阅，避免评论仍显示待审阅或存疑。
	updates := map[string]any{
		"status":         req.Status,
		"ai_status":      model.CommentAIStatusReviewed,
		"ai_reviewed_at": time.Now(),
	}
	if customReason != "" {
		// 管理员在审核弹窗中编辑了理由，以管理员填写的内容为准。
		updates["ai_reason"] = customReason
	} else if strings.TrimSpace(comment.AIReason) == "" {
		// 没有自定义理由且原评论没有理由时，补充默认人工审核说明；原理由非空则沿用上一次理由。
		if req.Status == model.CommentStatusPublished {
			updates["ai_reason"] = manualReviewReason + "：通过"
		} else {
			updates["ai_reason"] = manualReviewReason + "：驳回"
		}
	}
	if err := dao.Db.Model(&model.Comment{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		helper.Error(c, 1, "更新评论状态失败")
		return
	}
	msg := "评论已通过"
	if req.Status == model.CommentStatusRejected {
		msg = "评论已驳回"
	}
	helper.Success(c, gin.H{"id": id, "status": req.Status}, msg)
}

// UpdateReason 单独修改某条评论上一次的审核理由，不改变评论状态与审阅状态。
//
// 接口契约：
//
//	PUT /admin/comment/:id/reason  {"reason":"新的审核理由"}
func (r commentManagement) UpdateReason(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "评论 ID 不合法")
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "审核理由参数格式不正确")
		return
	}
	reason, msg := normalizeReviewReason(req.Reason)
	if msg != "" {
		helper.Error(c, 1, msg)
		return
	}
	if reason == "" {
		helper.Error(c, 1, "审核理由不能为空")
		return
	}

	var comment model.Comment
	if err := dao.Db.Select("id").First(&comment, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "评论不存在")
			return
		}
		helper.Error(c, 1, "获取评论失败，请稍后重试")
		return
	}

	if err := dao.Db.Model(&model.Comment{}).
		Where("id = ?", id).
		Update("ai_reason", reason).Error; err != nil {
		helper.Error(c, 1, "修改审核理由失败")
		return
	}
	helper.Success(c, gin.H{"id": id, "reason": reason}, "修改审核理由成功")
}

// Batch 批量操作评论：批量通过、批量驳回或批量删除。
// 通过/驳回时 reason 为空表示沿用每条评论上一次的理由（没有理由则补充默认人工审核说明），
// 传入 reason 表示统一重写为管理员填写的理由；删除不需要理由。
//
// 接口契约：
//
//	POST /admin/comment/batch  {"ids":[1,2],"action":"approve|reject|delete","reason":"可选"}
func (r commentManagement) Batch(c *gin.Context) {
	var req struct {
		IDs    []int64 `json:"ids" binding:"required"`
		Action string  `json:"action" binding:"required"`
		Reason *string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "批量操作参数格式不正确")
		return
	}
	if len(req.IDs) == 0 {
		helper.Error(c, 1, "请选择要操作的评论")
		return
	}
	seen := make(map[int64]struct{}, len(req.IDs))
	ids := make([]int64, 0, len(req.IDs))
	for _, id := range req.IDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		helper.Error(c, 1, "评论 ID 不合法")
		return
	}
	if len(ids) > 100 {
		helper.Error(c, 1, "一次最多操作 100 条评论")
		return
	}

	action := strings.ToLower(strings.TrimSpace(req.Action))
	switch action {
	case "delete":
		var affected int64
		err := dao.Db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Where("comment_id IN ?", ids).Delete(&model.AIReviewLog{}).Error; err != nil {
				return err
			}
			result := tx.Where("id IN ?", ids).Delete(&model.Comment{})
			if result.Error != nil {
				return result.Error
			}
			affected = result.RowsAffected
			return nil
		})
		if err != nil {
			log.Printf("批量删除评论失败 ids=%v: %v", ids, err)
			helper.Error(c, 1, "批量删除评论失败，请稍后重试")
			return
		}
		if affected == 0 {
			helper.Error(c, 1, "评论不存在")
			return
		}
		helper.Success(c, gin.H{"count": affected}, fmt.Sprintf("已删除 %d 条评论", affected))
	case "approve", "reject":
		customReason := ""
		if req.Reason != nil {
			var msg string
			customReason, msg = normalizeReviewReason(*req.Reason)
			if msg != "" {
				helper.Error(c, 1, msg)
				return
			}
		}
		status := model.CommentStatusPublished
		defaultReason := manualReviewReason + "：通过"
		msg := "已通过"
		if action == "reject" {
			status = model.CommentStatusRejected
			defaultReason = manualReviewReason + "：驳回"
			msg = "已驳回"
		}
		updates := map[string]any{
			"status":         status,
			"ai_status":      model.CommentAIStatusReviewed,
			"ai_reviewed_at": time.Now(),
		}
		if customReason != "" {
			updates["ai_reason"] = customReason
		} else {
			// 沿用上一次理由：仅在原理由为空时补充默认人工审核说明。
			updates["ai_reason"] = gorm.Expr(
				"CASE WHEN ai_reason IS NULL OR TRIM(ai_reason) = '' THEN ? ELSE ai_reason END",
				defaultReason,
			)
		}
		result := dao.Db.Model(&model.Comment{}).Where("id IN ?", ids).Updates(updates)
		if result.Error != nil {
			helper.Error(c, 1, "批量审核评论失败")
			return
		}
		if result.RowsAffected == 0 {
			helper.Error(c, 1, "评论不存在")
			return
		}
		helper.Success(c, gin.H{"count": result.RowsAffected, "status": status}, fmt.Sprintf("%s %d 条评论", msg, result.RowsAffected))
	default:
		helper.Error(c, 1, "批量操作类型不合法")
	}
}

// normalizeReviewReason 去首尾空格并校验审核理由长度。
func normalizeReviewReason(raw string) (string, string) {
	reason := strings.TrimSpace(raw)
	if utf8.RuneCountInString(reason) > maxAIReasonRunes {
		return "", "审核理由不能超过 500 个字符"
	}
	return reason, ""
}

// ReReviewPending 把当前所有待审核（status=0）的评论重置为待审阅并提交 AI 重新审核。
// 请求示例：POST /admin/comment/review-pending
func (r commentManagement) ReReviewPending(c *gin.Context) {
	ids := make([]int64, 0)
	if err := dao.Db.Model(&model.Comment{}).
		Where("status = ?", model.CommentStatusPending).
		Order("id ASC").
		Pluck("id", &ids).Error; err != nil {
		helper.Error(c, 1, "获取待审核评论失败")
		return
	}
	if len(ids) == 0 {
		helper.Success(c, gin.H{"count": 0, "ids": ids}, "当前没有待审核的评论")
		return
	}

	updates := map[string]any{
		"ai_status":      model.CommentAIStatusPending,
		"ai_reason":      "",
		"ai_reviewed_at": nil,
	}
	if err := dao.Db.Model(&model.Comment{}).
		Where("id IN ?", ids).
		Updates(updates).Error; err != nil {
		helper.Error(c, 1, "批量重新提交审阅失败")
		return
	}
	for _, id := range ids {
		worker.Enqueue(id)
	}
	helper.Success(c, gin.H{"count": len(ids), "ids": ids}, fmt.Sprintf("已提交 %d 条待审核评论进行 AI 审阅", len(ids)))
}

// ReReview 重新审阅评论，支持两种方式：
//   - mode=ai：重置为待审待审阅并重新提交 AI 审阅；
//   - mode=manual：不调用 AI，标记为审阅存疑并回到待审状态，由管理员人工通过或驳回。
//
// 接口契约：
//
//	POST /admin/comment/:id/review  {"mode":"ai"} 或 {"mode":"manual"}
func (r commentManagement) ReReview(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "评论 ID 不合法")
		return
	}

	mode := "ai"
	if c.Request.ContentLength != 0 {
		var req struct {
			Mode string `json:"mode"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			helper.Error(c, 1, "审阅方式参数格式不正确")
			return
		}
		if m := strings.ToLower(strings.TrimSpace(req.Mode)); m != "" {
			mode = m
		}
	}
	if mode != "ai" && mode != "manual" {
		helper.Error(c, 1, "审阅方式不合法")
		return
	}

	var comment model.Comment
	if err := dao.Db.Select("id").First(&comment, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "评论不存在")
			return
		}
		helper.Error(c, 1, "获取评论失败，请稍后重试")
		return
	}

	if mode == "manual" {
		updates := map[string]any{
			"status":         model.CommentStatusPending,
			"ai_status":      model.CommentAIStatusDoubtful,
			"ai_reason":      "管理员转入人工审阅，等待人工复核",
			"ai_reviewed_at": time.Now(),
		}
		if err := dao.Db.Model(&model.Comment{}).Where("id = ?", id).Updates(updates).Error; err != nil {
			helper.Error(c, 1, "转入人工审阅失败")
			return
		}
		helper.Success(c, gin.H{"id": id, "mode": "manual"}, "已转入人工审阅")
		return
	}

	updates := map[string]any{
		"status":         model.CommentStatusPending,
		"ai_status":      model.CommentAIStatusPending,
		"ai_reason":      "",
		"ai_reviewed_at": nil,
	}
	if err := dao.Db.Model(&model.Comment{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		helper.Error(c, 1, "重新提交审阅失败")
		return
	}
	worker.Enqueue(id)
	helper.Success(c, gin.H{"id": id, "mode": "ai"}, "已重新提交 AI 审阅")
}

// Delete 管理员删除任意一条评论。
//
// 接口契约：
//
//	DELETE /admin/comment/:id
func (r commentManagement) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "评论 ID 不合法")
		return
	}

	var deleted int64
	err = dao.Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("comment_id = ?", id).Delete(&model.AIReviewLog{}).Error; err != nil {
			return err
		}
		result := tx.Where("id = ?", id).Delete(&model.Comment{})
		if result.Error != nil {
			return result.Error
		}
		deleted = result.RowsAffected
		return nil
	})
	if err != nil {
		log.Printf("删除评论失败 comment_id=%d: %v", id, err)
		helper.Error(c, 1, "删除评论失败，请稍后重试")
		return
	}
	if deleted == 0 {
		helper.Error(c, 1, "评论不存在")
		return
	}

	helper.Success(c, nil, "删除评论成功")
}

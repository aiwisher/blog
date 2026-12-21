package front

import (
	"blog/dao"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/helper"
	"blog/worker"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	maxCommentLength      = 500
	maxCommentBytes       = 2000
	maxCommentBodyBytes   = 32 << 10 // 评论接口请求体上限 32KB，防止超大 JSON 消耗内存
	commentUserDailyLimit = 20       // 同一用户 24 小时内最多评论条数
	commentIPWindow       = 10 * time.Minute
	commentIPMax          = 10 // 同一 IP 10 分钟内最多评论条数
)

var (
	errCommentTooFrequent = errors.New("comment too frequent")
	errCommentDailyLimit  = errors.New("comment daily limit reached")
)

// ipRateLimiter 是单实例进程内的 IP 滑动窗口限流器，重启后计数清零。
type ipRateLimiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func (l *ipRateLimiter) Allow(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.hits == nil {
		l.hits = make(map[string][]time.Time)
	}
	cutoff := now.Add(-commentIPWindow)
	if len(l.hits) > 4096 {
		for key, times := range l.hits {
			kept := times[:0]
			for _, t := range times {
				if t.After(cutoff) {
					kept = append(kept, t)
				}
			}
			if len(kept) == 0 {
				delete(l.hits, key)
			} else {
				l.hits[key] = kept
			}
		}
	}
	times := l.hits[ip]
	kept := times[:0]
	for _, t := range times {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= commentIPMax {
		l.hits[ip] = kept
		return false
	}
	l.hits[ip] = append(kept, now)
	return true
}

var commentIPLimiter = &ipRateLimiter{hits: make(map[string][]time.Time)}

// GetCommentsReq 是评论列表接口的查询参数。
type GetCommentsReq struct {
	ArticleId int `form:"articleId"` // 文章 ID
	Page      int `form:"page"`      // 页码，从 1 开始
	PageSize  int `form:"pageSize"`  // 每页条数，默认 20，最大 50
}

// CommentItem 是评论列表中的单条评论，用户昵称和头像从用户相关表关联补全。
type CommentItem struct {
	ID        int64     `json:"id"`
	ArticleID int64     `json:"article_id"`
	UserID    int64     `json:"user_id"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// CommentListResp 是评论列表接口的响应数据，最新的评论排在最前面。
type CommentListResp struct {
	List  []CommentItem `json:"list"`
	Total int           `json:"total"`
}

// CreateCommentReq 是发表评论的请求体。
type CreateCommentReq struct {
	ArticleId int64  `json:"article_id"`
	Content   string `json:"content"`
}

// GetComments 查询指定文章的评论列表，游客也可以访问。
// 请求示例：GET /get_comments?articleId=1
func GetComments(c *gin.Context) {
	var req GetCommentsReq
	if err := c.ShouldBindQuery(&req); err != nil {
		helper.Error(c, 1, "查询参数格式不正确")
		return
	}
	if req.ArticleId <= 0 {
		helper.Error(c, 1, "文章 ID 不合法")
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 50 {
		req.PageSize = 20
	}

	var total int64
	if err := dao.Db.Model(&model.Comment{}).
		Where("article_id = ? AND status = ?", req.ArticleId, model.CommentStatusPublished).
		Count(&total).Error; err != nil {
		log.Printf("统计评论总数失败 article_id=%d: %v", req.ArticleId, err)
		helper.Error(c, 1, "获取评论列表失败，请稍后重试")
		return
	}

	// 评论本身只存 user_id，展示需要的昵称和头像通过关联查询补全。
	// user_profile 可能还没有记录，所以用 LEFT JOIN，头像缺省返回空串。
	list := make([]CommentItem, 0)
	if err := dao.Db.Table(model.TableNameComment+" AS c").
		Select("c.id, c.article_id, c.user_id, c.content, c.created_at, u.nickname, COALESCE(p.avatar, '') AS avatar").
		Joins("JOIN `user` AS u ON u.id = c.user_id").
		Joins("LEFT JOIN user_profile AS p ON p.user_id = c.user_id").
		Where("c.article_id = ? AND c.status = ?", req.ArticleId, model.CommentStatusPublished).
		Order("c.id DESC").
		Limit(req.PageSize).
		Offset((req.Page - 1) * req.PageSize).
		Scan(&list).Error; err != nil {
		log.Printf("查询评论列表失败 article_id=%d: %v", req.ArticleId, err)
		helper.Error(c, 1, "获取评论列表失败，请稍后重试")
		return
	}

	helper.Success(c, CommentListResp{List: list, Total: int(total)}, "获取评论列表成功")
}

// sanitizeCommentContent 清洗评论内容：统一换行、折叠过多空行、移除控制字符和零宽/方向控制字符。
func sanitizeCommentContent(raw string) string {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	var b strings.Builder
	b.Grow(len(raw))
	newlineRun := 0
	for _, r := range raw {
		if r == '\n' {
			newlineRun++
			if newlineRun <= 2 {
				b.WriteRune('\n')
			}
			continue
		}
		newlineRun = 0
		if r == '\t' || unicode.IsPrint(r) {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// CreateComment 发表一条评论，需要登录。
// 请求示例：POST /comment {"article_id":1,"content":"写得很清楚"}
func CreateComment(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}

	// 限制请求体大小，避免超大 JSON 在参数绑定阶段消耗内存和 CPU。
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxCommentBodyBytes)
	var req CreateCommentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			helper.Error(c, 1, "请求内容过大")
			return
		}
		helper.Error(c, 1, "评论参数格式不正确")
		return
	}
	if req.ArticleId <= 0 {
		helper.Error(c, 1, "文章 ID 不合法")
		return
	}

	content := sanitizeCommentContent(req.Content)
	if content == "" {
		helper.Error(c, 1, "评论内容不能为空")
		return
	}
	if utf8.RuneCountInString(content) > maxCommentLength {
		helper.Error(c, 1, "评论内容不能超过 500 个字")
		return
	}
	if len(content) > maxCommentBytes {
		helper.Error(c, 1, "评论内容过长，请精简后再发表")
		return
	}

	// 先确认文章存在且已发布，避免给不存在或草稿文章写入评论。
	var article model.Article
	if err := dao.Db.Select("id").
		Where("status = ?", model.ArticleStatusPublished).
		First(&article, req.ArticleId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "文章不存在")
			return
		}
		helper.Error(c, 1, "发表评论失败，请稍后重试")
		return
	}

	ip := c.RemoteIP()
	if ip == "" {
		ip = "unknown"
	}
	if !commentIPLimiter.Allow(ip, time.Now()) {
		helper.Error(c, 1, "操作过于频繁，请稍后再试")
		return
	}

	comment := model.Comment{
		ArticleID: req.ArticleId,
		UserID:    info.UID,
		Content:   content,
		Status:    model.CommentStatusPending,
		AIStatus:  model.CommentAIStatusPending,
	}
	// 事务 + 用户行锁保证限流判断和插入原子执行，避免并发请求绕过冷却时间。
	err := dao.Db.Transaction(func(tx *gorm.DB) error {
		var user model.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id").First(&user, info.UID).Error; err != nil {
			return err
		}
		var recentCount int64
		// created_at 由数据库 CURRENT_TIMESTAMP 生成，这里统一用数据库时间比较。
		if err := tx.Model(&model.Comment{}).
			Where("user_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL 10 SECOND)", info.UID).
			Count(&recentCount).Error; err != nil {
			return err
		}
		if recentCount > 0 {
			return errCommentTooFrequent
		}
		var dailyCount int64
		if err := tx.Model(&model.Comment{}).
			Where("user_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL 24 HOUR)", info.UID).
			Count(&dailyCount).Error; err != nil {
			return err
		}
		if dailyCount >= commentUserDailyLimit {
			return errCommentDailyLimit
		}
		return tx.Create(&comment).Error
	})
	if err != nil {
		switch {
		case errors.Is(err, errCommentTooFrequent):
			helper.Error(c, 1, "评论太频繁，请稍后再试")
		case errors.Is(err, errCommentDailyLimit):
			helper.Error(c, 1, "24 小时内评论数量已达上限（20 条）")
		case errors.Is(err, gorm.ErrRecordNotFound):
			helper.Error(c, 1, "用户不存在或登录已失效")
		default:
			helper.Error(c, 1, "发表评论失败，请稍后重试")
		}
		return
	}
	worker.Enqueue(comment.ID)

	helper.Success(c, gin.H{"id": comment.ID, "status": comment.Status}, "评论已提交，AI 审阅通过后将展示")
}

// DeleteComment 删除一条评论：本人可以删自己的，管理员可以删任意评论。
// 请求示例：DELETE /comment/1
func DeleteComment(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, 1, "请先登录")
		return
	}

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "评论 ID 不合法")
		return
	}

	var comment model.Comment
	if err := dao.Db.First(&comment, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "评论不存在")
			return
		}
		helper.Error(c, 1, "删除评论失败，请稍后重试")
		return
	}
	if comment.UserID != info.UID && info.Role != 1 {
		helper.Error(c, 1, "只能删除自己的评论")
		return
	}

	err = dao.Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("comment_id = ?", id).Delete(&model.AIReviewLog{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.Comment{}, id).Error
	})
	if err != nil {
		log.Printf("删除评论失败 comment_id=%d: %v", id, err)
		helper.Error(c, 1, "删除评论失败，请稍后重试")
		return
	}

	helper.Success(c, nil, "删除评论成功")
}

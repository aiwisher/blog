// Package admin 实现博客后台（/admin）的文章管理接口。
//
// 它和前台接口（handler/front）的区别：
//   - 后台接口全部注册在 router/router.go 的 /admin 路由组下，请求必须依次经过
//     middleware.AuthRequired（校验 JWT 是否有效）和 middleware.AdminRequired
//     （校验角色 role == 1），所以 handler 里可以放心假设“调用者已登录且是管理员”；
//   - 统一用 helper.Success / helper.Error 返回，HTTP 状态码恒为 200，
//     真正表示业务成败的是响应体里的 code 字段（0 成功，非 0 失败）。
package admin

import (
	"blog/dao"       // dao.Db：进程内全局唯一的 *gorm.DB 数据库连接
	"blog/dao/auth"  // auth.Get：从 gin.Context 读取登录中间件写入的 UID / Role
	"blog/dao/model" // gentool 生成的表模型（Article、ArticleTag、User 等）
	"blog/helper"    // helper.Success / helper.Error：项目统一的响应格式
	"errors"         // errors.New 造错误、errors.Is 判断错误链里有没有某个哨兵错误
	"strconv"        // strconv.ParseInt：把 URL 里的字符串 id 转成 int64
	"strings"        // strings.TrimSpace：去掉首尾空白字符

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// articleManagement 是后台文章管理接口的处理器集合。
// 它没有任何字段（无状态），所以进程里只需要一个实例即可。
// 方法用值接收者 (r articleManagement) 定义，这样调用方既可以用
// admin.ArticleManagement.Index，也可以把方法值直接注册到路由上。
type articleManagement struct{}

// ArticleManagement 是导出的单例，供 main.go 注册路由时引用。
// 在 init 里赋值是为了保证“包导入完成时一定已初始化”，
// 避免 main 里直接依赖零值变量的书写顺序。
var ArticleManagement articleManagement

func init() {
	ArticleManagement = articleManagement{}
}

// Index 分页查询后台文章列表。
//
// 接口契约：
//
//	GET /admin/article/list?page=1&pageSize=10&categoryId=4&keyword=go
//	响应 data：{"list":[文章...],"total":总条数}
//
// 处理流程：绑定查询参数 → 兜底分页参数 → 拼筛选条件 → 统计总数 → 查询当前页。
func (r articleManagement) Index(c *gin.Context) {
	// Req / Resp 定义在函数内部：它们只服务于这一个接口，
	// 放进来可以缩小作用域，避免污染包级命名空间。
	type Req struct {
		// form tag 决定 URL 查询参数名，ShouldBindQuery 按它绑定。
		// 注意：查询参数名是大小写敏感的，前端传的是 categoryId / pageSize。
		Page       int    `form:"page"`       // 页码，从 1 开始
		PageSize   int    `form:"pageSize"`   // 每页条数，最大 10
		CategoryId int    `form:"categoryId"` // 分类 ID，0 表示不按分类筛选
		Keyword    string `form:"keyword"`    // 标题关键字，空串表示不筛选
	}
	// Resp 里的文章直接带 category_id 字段（一篇文章只属于一个分类）。
	type Resp struct {
		// json tag 决定序列化后的键名，前端按 list / total 解析。
		List  []model.Article `json:"list"`
		Total int             `json:"total"`
	}

	req := Req{}
	// ShouldBindQuery 只读取 URL 上的查询参数（不会读 JSON body）。
	// 绑定失败通常意味着参数类型不对，例如 page=abc。
	if err := c.ShouldBindQuery(&req); err != nil {
		helper.Error(c, 1, err.Error())
		return
	}

	// 分页参数兜底：页码最小 1；每页条数默认 10，且不允许超过 10。
	// 这是服务端的自我保护——不能信任客户端传来的上限，否则一次请求可能拖走全表。
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 10 {
		req.PageSize = 10
	}

	// 构造基础查询。此时还没有执行 SQL，只是攒条件。
	// dao.Db.Model(&model.Article{}) 告诉 GORM 目标是 article 表。
	query := dao.Db.Model(&model.Article{})

	// categoryId > 0 才追加分类条件。
	// 一篇文章只属于一个分类，分类直接保存在 article.category_id 上。
	// 关键点：GORM 的链式方法每次都会返回“新的” *gorm.DB（复制一份 Statement），
	// 必须用 query = query.Where(...) 接住返回值，否则条件会静默丢失。
	if req.CategoryId > 0 {
		query = query.Where("article.category_id = ?", req.CategoryId)
	}

	// 关键字模糊匹配标题。
	// 这里用 ? 占位符而不是字符串拼接：参数由数据库驱动转义，能避免 SQL 注入。
	// 注意 LIKE 里的 % 是通配符；如果关键字本身包含 % 或 _，会被当成通配符使用。
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		query = query.Where("title LIKE ?", "%"+keyword+"%")
	}

	// 先统计“满足筛选条件”的总数，前端用它计算总页数。
	// Count 会在独立的新会话里执行 SELECT count(*)，不会影响后面 query 的分页参数。
	var total int64
	if err := query.Count(&total).Error; err != nil {
		helper.Error(c, 1, err.Error())
		return
	}

	// 用 make 初始化空切片，保证没有数据时 JSON 序列化出 [] 而不是 null，
	// 前端就可以直接 .length，不用额外判空。
	list := make([]model.Article, 0)

	// 分页偏移量：第 1 页 offset=0，第 2 页 offset=pageSize，依此类推。
	offset := (req.Page - 1) * req.PageSize

	// Limit + Offset + Order 生成当前页 SQL：ORDER BY id DESC LIMIT ? OFFSET ?。
	// 按 id 倒序等价于“新文章在前”，也保证了分页顺序稳定。
	if err := query.Limit(req.PageSize).Offset(offset).Order("id desc").Find(&list).Error; err != nil {
		helper.Error(c, 1, err.Error())
		return
	}

	// total 是 int64，这里显式转成 int 与 Resp 对齐（文章量级远小于 int 上限）。
	helper.Success(c, Resp{List: list, Total: int(total)}, "获取文章列表成功")
}

// articleUpsertReq 是新增（Create）和修改（Update）共用的请求体。
// upsert 在这里是“写入”的意思：两个接口字段完全一样，所以复用同一个结构体。
type articleUpsertReq struct {
	// binding:"required" 由 ShouldBindJSON 触发校验：
	//   - 字符串：空串 "" 算未提供；
	//   - 切片：nil 或长度为 0 算未提供。
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
	// 一篇文章只能属于一个分类，分类 ID 必填且必须为正数。
	CategoryID int64 `json:"category_id" binding:"required"`
	// 标签可以为空（文章不一定打标签），所以不加 required。
	TagIDs []int64 `json:"tag_ids"`
}

// articleDetailResp 是编辑页回显所需的数据。
// 不直接返回 model.Article，是为了只暴露编辑需要的字段，
// 同时把关系表里的标签 ID 合并进来，让前端一次请求拿到全部表单数据。
type articleDetailResp struct {
	ID         int64   `json:"id"`
	Title      string  `json:"title"`
	Content    string  `json:"content"`
	CategoryID int64   `json:"category_id"`
	TagIDs     []int64 `json:"tag_ids"`
}

// currentUser 取出“当前登录用户”的 ID 和昵称，用于文章归属与作者展示名。
//
// 为什么不在请求体里让前端传 author / user_id？
// 因为客户端数据不可信：前端传什么就能写什么，可能冒充别人。
// 正确做法是从服务端验签后的 JWT 里拿 UID，再回数据库查用户信息。
func currentUser(c *gin.Context) (model.User, error) {
	// auth.Get 读取的是 AuthRequired 中间件在验签成功后写入上下文的登录信息。
	info, ok := auth.Get(c)
	if !ok {
		return model.User{}, errors.New("登录状态无效")
	}

	var u model.User
	// 只查需要的列，避免把 password_hash 读进内存。
	// First(&u, info.UID) 等价于 WHERE id = ? LIMIT 1（按主键查询）。
	if err := dao.Db.Select("id, nickname").First(&u, info.UID).Error; err != nil {
		return model.User{}, errors.New("当前登录用户不存在")
	}
	return u, nil
}

// replaceArticleTags 用给定的标签集合“全量覆盖”一篇文章的标签关系。
//
// 策略：先删掉该文章所有旧关系，再批量插入新关系。
// 相比“逐条对比增删”，这种写法简单、幂等，也不需要先查旧数据；
// 标签数量很少（个位数到几十），成本可以接受。
//
// 必须在事务中调用：如果删完旧标签、插入新标签时失败，
// 事务回滚能避免文章变成“没有任何标签”的中间状态。
func replaceArticleTags(tx *gorm.DB, articleID int64, tagIDs []int64) error {
	// 先清空旧关系。注意 Delete 必须带 Where，否则会删全表。
	if err := tx.Where("article_id = ?", articleID).Delete(&model.ArticleTag{}).Error; err != nil {
		return err
	}

	// seen 用来去重：客户端可能重复传同一个 tag_id，
	// 而 article_tag 的主键是 (article_id, tag_id)，重复插入会报主键冲突。
	seen := make(map[int64]struct{}, len(tagIDs))
	rows := make([]model.ArticleTag, 0, len(tagIDs))
	for _, tagID := range tagIDs {
		// 跳过非法 ID（0 / 负数），避免写入脏数据。
		if tagID <= 0 {
			continue
		}
		if _, dup := seen[tagID]; dup {
			continue
		}
		seen[tagID] = struct{}{}
		rows = append(rows, model.ArticleTag{ArticleID: articleID, TagID: tagID})
	}

	// 没有有效标签时直接返回，避免执行一条空的 INSERT。
	if len(rows) == 0 {
		return nil
	}

	// Create 传切片时，GORM 会生成一条批量 INSERT（多个 VALUES），
	// 比在循环里逐条插入少很多次数据库往返。
	return tx.Create(&rows).Error
}

// Create 新增一篇文章。
//
// 接口契约：
//
//	POST /admin/article
//	body：{"title":"...","content":"...","category_id":4,"tag_ids":[1,2]}
//	响应 data：{"id":新文章ID}
//
// 作者不由客户端决定，而是从登录态解析（防止冒充）；
// 文章主体和标签关系在同一个事务里写入，保证要么都成功、要么都失败。
func (r articleManagement) Create(c *gin.Context) {
	var req articleUpsertReq
	// ShouldBindJSON 解析请求体，并按 json tag + binding 规则做校验。
	// 失败时不把底层错误直接抛给用户，只返回统一的提示，避免暴露内部细节。
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "标题、内容和分类不能为空")
		return
	}

	// binding:"required" 认为 "   " 是“有值”的，所以还要 TrimSpace 后判空，
	// 防止只靠空格绕过校验。
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || strings.TrimSpace(req.Content) == "" {
		helper.Error(c, 1, "标题和内容不能为空")
		return
	}
	if req.CategoryID <= 0 {
		helper.Error(c, 1, "分类不能为空")
		return
	}

	// 注意：这里只对 Title 回写 trim 后的值；
	// Content 只用来判空，保存时仍使用原始字符串，保留正文的排版和首尾格式。
	user, err := currentUser(c)
	if err != nil {
		helper.Error(c, 1, err.Error())
		return
	}

	article := model.Article{
		CategoryID: req.CategoryID,
		Author:     user.Nickname,
		// UserID 是文章归属的唯一依据，后续“我的文章”和置顶校验都按它查。
		UserID:  user.ID,
		Title:   req.Title,
		Content: req.Content,
		// ID、CreatedAt、ViewCount 故意不赋值：
		//   - ID 由数据库自增；
		//   - CreatedAt 有 DEFAULT CURRENT_TIMESTAMP；
		//   - ViewCount 有 DEFAULT 0。
		// GORM 遇到带 default 标签的零值字段会省略该列，让数据库默认值生效。
	}

	// Transaction 会把 tx 传进回调：
	//   - 回调返回 nil → 提交事务；
	//   - 回调返回 error → 自动回滚。
	// 这样“插入文章”和“写入标签关系”是一个原子操作，
	// 不会出现文章创建成功但标签没写进去的半成品数据。
	err = dao.Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&article).Error; err != nil {
			return err
		}
		// Create 成功后 GORM 会把自增主键回填到 article.ID，
		// 所以紧接着就能用它插标签关系。
		return replaceArticleTags(tx, article.ID, req.TagIDs)
	})
	if err != nil {
		helper.Error(c, 1, "新增文章失败："+err.Error())
		return
	}

	// 只返回新 ID，前端拿到后可以跳详情或刷新列表。
	helper.Success(c, gin.H{"id": article.ID}, "新增文章成功")
}

// Edit 查询单篇文章的完整数据，用于编辑页回显。
//
// 接口契约：
//
//	GET /admin/article/:id
//	响应 data：{id,title,content,category_id,tag_ids}
func (r articleManagement) Edit(c *gin.Context) {
	// c.Param("id") 取的是路由里的 :id 占位符；
	// 它是字符串，需要自己转成 int64，转换失败或 <=0 都视为非法 ID。
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "文章 ID 不合法")
		return
	}

	var article model.Article
	// First 按主键查询单条记录。查不到时返回哨兵错误 gorm.ErrRecordNotFound，
	// 用 errors.Is 判断而不是直接比较字符串，因为 GORM 可能包装错误。
	if err := dao.Db.First(&article, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "文章不存在")
			return
		}
		helper.Error(c, 1, err.Error())
		return
	}

	// tagIDs 初始化为空切片，保证前端拿到的是 [] 而不是 null。
	tagIDs := make([]int64, 0)
	// Pluck("tag_id") 只查一列：
	// SELECT tag_id FROM article_tag WHERE article_id = ?，
	// 比查整张关系表再手动取值更省内存。
	if err := dao.Db.Model(&model.ArticleTag{}).
		Where("article_id = ?", id).
		Pluck("tag_id", &tagIDs).Error; err != nil {
		helper.Error(c, 1, err.Error())
		return
	}

	// 转成专门的响应结构体，把标签 ID 合并进来，
	// 前端编辑表单一次请求就能填好所有字段。
	helper.Success(c, articleDetailResp{
		ID:         article.ID,
		Title:      article.Title,
		Content:    article.Content,
		CategoryID: article.CategoryID,
		TagIDs:     tagIDs,
	}, "获取文章成功")
}

// Update 修改文章内容、分类与标签。
//
// 接口契约：
//
//	PUT /admin/article/:id
//	body：同 Create
//
// 只允许改标题、正文、分类、标签；作者、浏览量和创建时间保持不变。
func (r articleManagement) Update(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "文章 ID 不合法")
		return
	}

	// 校验逻辑与 Create 完全一致，复用同一个请求体和同一套检查。
	var req articleUpsertReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "标题、内容和分类不能为空")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || strings.TrimSpace(req.Content) == "" {
		helper.Error(c, 1, "标题和内容不能为空")
		return
	}
	if req.CategoryID <= 0 {
		helper.Error(c, 1, "分类不能为空")
		return
	}

	err = dao.Db.Transaction(func(tx *gorm.DB) error {
		// 先确认文章存在，再更新。
		// 为什么不靠 Updates 的 RowsAffected 判断？
		// 因为 MySQL 在“新值和旧值完全相同”时 RowsAffected 也是 0，
		// 它无法区分“记录不存在”和“值没变化”，会误报“文章不存在”。
		var article model.Article
		if err := tx.Select("id").First(&article, id).Error; err != nil {
			return err
		}

		// 用 map 更新有三个好处：
		//   1. 白名单：只有列出的字段会被写，客户端无法篡改 author/view_count；
		//   2. map 里的零值也会被写入，而 struct Updates 会忽略零值字段；
		//   3. 不会像 Save 那样整行覆盖，避免把并发时的浏览量等字段写旧。
		// 分类直接写 article.category_id；标签是关系表，单独覆盖。
		if err := tx.Model(&model.Article{}).Where("id = ?", id).Updates(map[string]any{
			"title":       req.Title,
			"content":     req.Content,
			"category_id": req.CategoryID,
		}).Error; err != nil {
			return err
		}

		// 标签走“全量覆盖”，并且与文章更新在同一个事务里。
		return replaceArticleTags(tx, id, req.TagIDs)
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "文章不存在")
			return
		}
		helper.Error(c, 1, "修改文章失败："+err.Error())
		return
	}

	helper.Success(c, gin.H{"id": id}, "修改文章成功")
}

// Delete 删除一篇文章及其标签关联、评论。
//
// 接口契约：
//
//	DELETE /admin/article/:id
//
// 表结构里没有外键级联，所以必须手动先删子表，再删文章。
func (r articleManagement) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		helper.Error(c, 1, "文章 ID 不合法")
		return
	}

	err = dao.Db.Transaction(func(tx *gorm.DB) error {
		// 先删子表（标签关系表和评论表）。即使文章不存在，这一步也不会报错。
		if err := tx.Where("article_id = ?", id).Delete(&model.ArticleTag{}).Error; err != nil {
			return err
		}
		if err := tx.Where("article_id = ?", id).Delete(&model.Comment{}).Error; err != nil {
			return err
		}

		// 再删主表。RowsAffected 表示真正删掉的行数：
		// 0 说明该 id 没有对应文章，返回记录不存在的哨兵错误。
		result := tx.Where("id = ?", id).Delete(&model.Article{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})

	// 区分“文章不存在”和“数据库错误”，给前端更准确的提示。
	// 重复删除同一篇时第二次会得到“文章不存在”，语义上可以接受（接口近似幂等）。
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			helper.Error(c, 1, "文章不存在")
			return
		}
		helper.Error(c, 1, "删除文章失败："+err.Error())
		return
	}

	helper.Success(c, nil, "删除文章成功")
}

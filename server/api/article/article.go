package article

import (
	"mime/multipart"
	"time"
)

// TagItem 是文章响应中关联的标签。
type TagItem struct {
	ID   int64  `json:"id" description:"标签 ID"`
	Name string `json:"name" description:"标签名称"`
}

// ArticleItem 是文章接口返回的文章结构。
type ArticleItem struct {
	ID         int64     `json:"id" description:"文章 ID"`
	CategoryID int64     `json:"category_id" description:"所属分类 ID"`
	Author     string    `json:"author" description:"作者展示名"`
	UserID     int64     `json:"user_id" description:"作者用户 ID"`
	CreatedAt  time.Time `json:"created_at" description:"文章创建时间"`
	Title      string    `json:"title" description:"文章标题"`
	Content    string    `json:"content" description:"文章正文内容"`
	Status     int8      `json:"status" description:"文章状态：0 草稿，1 已发布"`
	ViewCount  int32     `json:"view_count" description:"文章浏览次数"`
	LikeCount  int32     `json:"like_count" description:"文章点赞数"`
}

// IndexReq 是首页列表接口的查询参数。
type IndexReq struct {
	Page       int    `form:"page" description:"页码，从 1 开始"`
	PageSize   int    `form:"pageSize" description:"每页条数，最大 10"`
	CategoryId int    `form:"categoryId" description:"分类 ID，0 表示不按分类筛选"`
	TagId      int    `form:"tagId" description:"标签 ID，0 表示不按标签筛选"`
	Keyword    string `form:"keyword" description:"标题关键字，空串表示不筛选"`
}

// IndexListItem 是首页列表中的单篇文章。
type IndexListItem struct {
	ID         int64     `json:"id" description:"文章 ID"`
	CategoryID int64     `json:"category_id" description:"所属分类 ID"`
	Title      string    `json:"title" description:"文章标题"`
	Author     string    `json:"author" description:"作者展示名"`
	CreatedAt  time.Time `json:"created_at" description:"文章创建时间"`
	ViewCount  int32     `json:"view_count" description:"文章浏览次数"`
	Tags       []TagItem `json:"tags" description:"文章关联的标签列表"`
}

// IndexResp 是首页列表的响应数据。
type IndexResp struct {
	List  []IndexListItem `description:"当前页文章列表"`
	Total int             `description:"符合条件的文章总数"`
}

// GetDetailsReq 是文章详情接口的查询参数。
type GetDetailsReq struct {
	ArticleId int `form:"articleId" description:"文章 ID"`
}

// ArticleCopyright 是文章详情页展示的版权信息。
type ArticleCopyright struct {
	Author     string `description:"原作者名称"`
	Link       string `description:"文章原文链接"`
	License    string `description:"版权协议名称"`
	LicenseURL string `description:"版权协议链接"`
	Statement  string `description:"完整版权声明文案"`
}

// GetDetailsResp 是文章详情接口的响应数据。
type GetDetailsResp struct {
	Article   ArticleItem      `description:"文章详情"`
	Tags      []TagItem        `description:"文章关联的标签列表"`
	Link      string           `description:"文章原文链接"`
	Liked     bool             `description:"当前登录用户是否已点赞，未登录时为 false"`
	Copyright ArticleCopyright `description:"文章版权信息"`
}

// ToggleLikeReq 是点赞/取消点赞请求。
type ToggleLikeReq struct {
	ArticleID int64 `json:"-" description:"文章 ID（来自路径参数）"`
}

// ToggleLikeResp 是点赞/取消点赞响应。
type ToggleLikeResp struct {
	Liked     bool  `json:"liked" description:"当前是否处于已点赞状态"`
	LikeCount int32 `json:"like_count" description:"操作后的文章点赞总数"`
}

// GetPinnedArticlesReq 无请求参数。
type GetPinnedArticlesReq struct{}

// PinnedArticleTag 是置顶文章关联的标签。
type PinnedArticleTag struct {
	ID   int64  `json:"id" description:"标签 ID"`
	Name string `json:"name" description:"标签名称"`
}

// PinnedArticleItem 是首页“个人置顶”卡片中的单篇文章。
type PinnedArticleItem struct {
	ID           int64              `json:"id" description:"文章 ID"`
	Title        string             `json:"title" description:"文章标题"`
	Author       string             `json:"author" description:"作者展示名"`
	CategoryID   int64              `json:"category_id" description:"所属分类 ID"`
	CategoryName string             `json:"category_name" description:"所属分类名称"`
	Summary      string             `json:"summary" description:"文章内容摘要"`
	CreatedAt    time.Time          `json:"created_at" description:"文章创建时间"`
	ViewCount    int32              `json:"view_count" description:"文章浏览次数"`
	Tags         []PinnedArticleTag `json:"tags" description:"文章关联的标签列表"`
}

// PinnedArticlesResp 是个人置顶接口的响应数据。
type PinnedArticlesResp struct {
	List []PinnedArticleItem `description:"置顶文章列表"`
}

// GetRankingsReq 无请求参数。
type GetRankingsReq struct{}

// Ranking 是浏览量排行榜中的单篇文章。
type Ranking struct {
	Rank      int    `json:"rank" description:"名次，从 1 开始"`
	ID        int64  `json:"id" description:"文章 ID"`
	Title     string `json:"title" description:"文章标题"`
	ViewCount int32  `json:"view_count" description:"文章浏览次数"`
}

// RankingResp 是排行榜接口的响应数据。
type RankingResp struct {
	List []Ranking `description:"按浏览量降序排列的文章列表"`
}

// AdminArticleListReq 是后台文章列表接口的查询参数。
type AdminArticleListReq struct {
	Page       int    `form:"page" description:"页码，从 1 开始"`
	PageSize   int    `form:"pageSize" description:"每页条数，最大 10"`
	CategoryId int    `form:"categoryId" description:"分类 ID，0 表示全部分类"`
	Keyword    string `form:"keyword" description:"标题关键字，空串表示不筛选"`
	Status     string `form:"status" description:"文章状态筛选：空串表示全部，0 草稿，1 已发布"`
}

// AdminArticleListResp 是后台文章列表接口的响应数据。
type AdminArticleListResp struct {
	List  []ArticleItem `json:"list" description:"当前页文章列表"`
	Total int           `json:"total" description:"符合条件的文章总数"`
}

// AdminArticleStatsReq 无请求参数。
type AdminArticleStatsReq struct{}

// ArticleStatsResp 是后台文章管理页顶部统计卡片的数据。
type ArticleStatsResp struct {
	Total     int64 `json:"total" description:"文章总数"`
	Published int64 `json:"published" description:"已发布文章数"`
	Draft     int64 `json:"draft" description:"草稿文章数"`
	ViewTotal int64 `json:"view_total" description:"全部文章总浏览量"`
}

// AIAssistReq 是文章 AI 写作助手的请求体。
type AIAssistReq struct {
	Title   string `json:"title" description:"文章标题"`
	Content string `json:"content" description:"文章正文或大纲内容"`
	Mode    string `json:"mode" description:"助手模式：complete 一键补全，polish 一键润色"`
	Prompt  string `json:"prompt" description:"本次请求的自定义提示词，留空使用默认提示词"`
}

// AIAssistResp 是文章 AI 写作助手的响应。
type AIAssistResp struct {
	Mode    string `json:"mode" description:"本次使用的助手模式"`
	Content string `json:"content" description:"AI 生成或润色后的正文内容"`
}

// ArticleUpsertReq 是新增和修改文章共用的请求体。
type ArticleUpsertReq struct {
	Title      string  `json:"title" description:"文章标题"`
	Content    string  `json:"content" description:"文章正文内容"`
	CategoryID int64   `json:"category_id" description:"所属分类 ID，草稿允许为 0"`
	TagIDs     []int64 `json:"tag_ids" description:"关联的标签 ID 列表"`
	Status     *int8   `json:"status" description:"文章状态：0 草稿，1 已发布；不传按已发布处理"`
}

// CreateArticleResp 是新增文章响应。
type CreateArticleResp struct {
	ID int64 `json:"id" description:"新建文章的 ID"`
}

// UploadArticleImageReq 是上传文章图片的请求体（multipart/form-data，字段名 image）。
type UploadArticleImageReq struct {
	Image *multipart.FileHeader `form:"image" binding:"required" description:"上传的文章图片文件"`
}

// UploadArticleImageResp 是上传文章图片响应。
type UploadArticleImageResp struct {
	URL string `json:"url" description:"上传后可访问的图片地址"`
}

// AdminArticleDetailReq 是后台文章详情/编辑回显请求。
type AdminArticleDetailReq struct {
	ID int64 `json:"-" description:"文章 ID（来自路径参数）"`
}

// ArticleDetailResp 是编辑页回显所需的数据。
type ArticleDetailResp struct {
	ID         int64   `json:"id" description:"文章 ID"`
	Title      string  `json:"title" description:"文章标题"`
	Content    string  `json:"content" description:"文章正文内容"`
	CategoryID int64   `json:"category_id" description:"所属分类 ID"`
	TagIDs     []int64 `json:"tag_ids" description:"关联的标签 ID 列表"`
	Status     int8    `json:"status" description:"文章状态：0 草稿，1 已发布"`
}

// UpdateArticleReq 是修改文章请求体。
type UpdateArticleReq struct {
	ID               int64 `json:"-" description:"文章 ID（来自路径参数）"`
	ArticleUpsertReq `description:"文章标题、正文、分类、标签和状态"`
}

// UpdateArticleResp 是修改文章响应。
type UpdateArticleResp struct {
	ID int64 `json:"id" description:"被修改文章的 ID"`
}

// DeleteArticleReq 是删除文章请求。
type DeleteArticleReq struct {
	ID int64 `json:"-" description:"文章 ID（来自路径参数）"`
}

// DeleteArticleResp 是删除文章响应。
type DeleteArticleResp struct{}

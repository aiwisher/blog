package tag

// GetTagListReq 无请求参数。
type GetTagListReq struct{}

// TagItem 是标签列表返回项。
type TagItem struct {
	ID   int64  `json:"id" description:"标签 ID"`
	Name string `json:"name" description:"标签名称"`
}

// GetTagResp 是标签列表接口的响应数据。
type GetTagResp struct {
	List []TagItem `description:"全部标签列表"`
}

// AdminTagListReq 是后台标签列表查询参数。
type AdminTagListReq struct {
	Keyword string `form:"keyword" description:"标签名称搜索关键字"`
}

// TagListItem 是后台标签列表的返回项，包含标签下的文章数量。
type TagListItem struct {
	ID           int64  `json:"id" description:"标签 ID"`
	Name         string `json:"name" description:"标签名称"`
	ArticleCount int64  `json:"article_count" description:"关联该标签的文章数量"`
}

// TagListResp 是后台标签列表响应。
type TagListResp struct {
	List []TagListItem `json:"list" description:"标签列表"`
}

// TagSaveReq 是新增和修改标签共用的请求体。
type TagSaveReq struct {
	ID   int64  `json:"-" description:"标签 ID（修改时来自路径参数）"`
	Name string `json:"name" binding:"required" description:"标签名称"`
}

// TagCreateResp 是新增标签响应。
type TagCreateResp struct {
	ID int64 `json:"id" description:"新建标签的 ID"`
}

// TagUpdateResp 是修改标签响应。
type TagUpdateResp struct {
	ID int64 `json:"id" description:"被修改标签的 ID"`
}

// DeleteTagReq 是删除标签请求。
type DeleteTagReq struct {
	ID int64 `json:"-" description:"标签 ID（来自路径参数）"`
}

// DeleteTagResp 是删除标签响应。
type DeleteTagResp struct{}

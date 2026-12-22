package category

// GetCategoryListReq 无请求参数。
type GetCategoryListReq struct{}

// CategoryItem 是分类列表返回项。
type CategoryItem struct {
	ID       int64  `json:"id" description:"分类 ID"`
	Name     string `json:"name" description:"分类名称"`
	ParentID int64  `json:"parent_id" description:"父分类 ID，0 表示顶级分类"`
}

// GetCategoryResp 是分类列表接口的响应数据。
type GetCategoryResp struct {
	List []CategoryItem `description:"全部分类列表"`
}

// AdminCategoryListReq 无请求参数。
type AdminCategoryListReq struct{}

// CategoryListResp 是后台分类列表响应。
type CategoryListResp struct {
	List []CategoryItem `json:"list" description:"全部分类列表"`
}

// CategorySaveReq 是新增和修改分类共用的请求体。
type CategorySaveReq struct {
	ID       int64  `json:"-" description:"分类 ID（修改时来自路径参数）"`
	Name     string `json:"name" binding:"required" description:"分类名称"`
	ParentID int64  `json:"parent_id" description:"父分类 ID，0 表示顶级分类"`
}

// CategoryCreateResp 是新增分类响应。
type CategoryCreateResp struct {
	ID int64 `json:"id" description:"新建分类的 ID"`
}

// CategoryUpdateResp 是修改分类响应。
type CategoryUpdateResp struct {
	ID int64 `json:"id" description:"被修改分类的 ID"`
}

// DeleteCategoryReq 是删除分类请求。
type DeleteCategoryReq struct {
	ID int64 `json:"-" description:"分类 ID（来自路径参数）"`
}

// DeleteCategoryResp 是删除分类响应。
type DeleteCategoryResp struct{}

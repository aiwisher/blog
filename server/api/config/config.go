package config

// GetSiteConfigReq 无请求参数。
type GetSiteConfigReq struct{}

// ConfigSaveReq 是新增和修改配置共用的请求体。
type ConfigSaveReq struct {
	ID        int64  `json:"-" description:"配置 ID（修改时来自路径参数）"`
	Name      string `json:"name" binding:"required" description:"配置项名称"`
	Value     string `json:"value" description:"配置项的值"`
	GroupName string `json:"group_name" description:"配置项所属分组"`
}

// ConfigItem 是后台配置列表中的配置项。
type ConfigItem struct {
	ID        int64  `json:"id" description:"配置 ID"`
	Name      string `json:"name" description:"配置项名称"`
	Value     string `json:"value" description:"配置项的值"`
	GroupName string `json:"group_name" description:"配置项所属分组"`
}

// AdminConfigListReq 是后台配置列表查询参数。
type AdminConfigListReq struct {
	Keyword   string `form:"keyword" description:"配置名模糊搜索关键字"`
	GroupName string `form:"group_name" description:"配置分组精确筛选"`
}

// ConfigListResp 是后台配置列表接口的响应数据。
type ConfigListResp struct {
	List   []ConfigItem `json:"list" description:"配置项列表"`
	Groups []string     `json:"groups" description:"全部配置分组名列表"`
}

// SiteConfigResp 是可公开的站点基础配置。
type SiteConfigResp struct {
	Title       string `json:"title" description:"站点标题"`
	Subtitle    string `json:"subtitle" description:"站点副标题"`
	ReportEmail string `json:"report_email" description:"举报与投诉联系邮箱"`
}

// ConfigCreateResp 是新增配置响应。
type ConfigCreateResp struct {
	ID int64 `json:"id" description:"新建配置的 ID"`
}

// ConfigUpdateResp 是修改配置响应。
type ConfigUpdateResp struct {
	ID int64 `json:"id" description:"被修改配置的 ID"`
}

// DeleteConfigReq 是删除配置请求。
type DeleteConfigReq struct {
	ID int64 `json:"-" description:"配置 ID（来自路径参数）"`
}

// DeleteConfigResp 是删除配置响应。
type DeleteConfigResp struct{}

package article

type frontHandler struct{}

type adminHandler struct{}

// Front 处理前台文章接口，Admin 处理后台文章管理接口。
var (
	Front = frontHandler{}
	Admin = adminHandler{}
)

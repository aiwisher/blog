package category

type frontHandler struct{}

type adminHandler struct{}

// Front 处理前台分类接口，Admin 处理后台分类管理接口。
var (
	Front = frontHandler{}
	Admin = adminHandler{}
)

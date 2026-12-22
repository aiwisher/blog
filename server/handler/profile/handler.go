package profile

type frontHandler struct{}

type adminHandler struct{}

// Front 处理前台个人资料接口，Admin 处理后台个人资料管理接口。
var (
	Front = frontHandler{}
	Admin = adminHandler{}
)

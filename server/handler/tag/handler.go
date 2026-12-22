package tag

type frontHandler struct{}

type adminHandler struct{}

// Front 处理前台标签接口，Admin 处理后台标签管理接口。
var (
	Front = frontHandler{}
	Admin = adminHandler{}
)

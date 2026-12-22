package comment

type frontHandler struct{}

type adminHandler struct{}

// Front 处理前台评论接口，Admin 处理后台评论审核接口。
var (
	Front = frontHandler{}
	Admin = adminHandler{}
)

package config

type frontHandler struct{}

type adminHandler struct{}

// Front 处理前台站点配置接口，Admin 处理后台配置管理接口。
var (
	Front = frontHandler{}
	Admin = adminHandler{}
)

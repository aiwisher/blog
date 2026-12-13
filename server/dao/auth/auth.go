package auth

import "github.com/gin-gonic/gin"

const loginInfoKey = "loginPayload"

type LoginInfo struct {
	UID  int64 `json:"uid"`
	Role int32 `json:"role"`
}

func Set(c *gin.Context, loginPayload LoginInfo) {
	c.Set(loginInfoKey, loginPayload)
}

func Get(c *gin.Context) (LoginInfo, bool) {
	v, exists := c.Get(loginInfoKey)
	if !exists {
		return LoginInfo{}, false
	}
	loginPayload := v.(LoginInfo)
	return loginPayload, true
}

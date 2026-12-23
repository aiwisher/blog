package account

// LoginReq 是登录请求体，仅支持使用邮箱摘要 + 密码摘要登录。
type LoginReq struct {
	EmailHash string `json:"email_hash" binding:"required" description:"邮箱的 SHA-256 十六进制摘要"`
	Password  string `json:"password" binding:"required" description:"密码的 SHA-256 十六进制摘要"`
}

// LoginResp 是登录成功后返回的数据。
type LoginResp struct {
	ID       int64  `json:"id" description:"用户 ID，即系统生成的十位账号"`
	Token    string `json:"token" description:"登录成功后签发的 JWT 令牌"`
	Nickname string `json:"nickname" description:"用户昵称"`
	Role     int32  `json:"role" description:"用户角色：0 读者，1 管理员"`
}

// SendEmailCodeReq 是发送邮箱验证码的请求体。
type SendEmailCodeReq struct {
	Email string `json:"email" binding:"required" description:"接收验证码的邮箱地址"`
}

// SendEmailCodeResp 是发送成功后的响应。
type SendEmailCodeResp struct {
	ExpiresInSeconds int    `json:"expires_in_seconds" description:"验证码有效期，单位秒"`
	DevCode          string `json:"dev_code,omitempty" description:"开发模式下返回的验证码明文，生产环境不返回"`
}

// VerifyEmailCodeReq 是校验邮箱验证码的请求体。
type VerifyEmailCodeReq struct {
	Email     string `json:"email" binding:"required" description:"待校验的邮箱地址"`
	EmailCode string `json:"email_code" binding:"required" description:"邮箱验证码"`
}

// VerifyEmailCodeResp 是校验邮箱验证码的响应。
type VerifyEmailCodeResp struct {
	Email    string `json:"email" description:"已校验的邮箱地址"`
	Verified bool   `json:"verified" description:"邮箱验证码是否校验通过"`
}

// RegisterReq 是注册请求体。
type RegisterReq struct {
	Nickname  string `json:"nickname" binding:"required" description:"用户昵称，允许重名"`
	Password  string `json:"password" binding:"required" description:"密码的 SHA-256 十六进制摘要"`
	Email     string `json:"email" binding:"required" description:"注册邮箱地址"`
	EmailCode string `json:"email_code" binding:"required" description:"邮箱验证码"`
}

// RegisterResp 是注册成功后返回的数据。
type RegisterResp struct {
	ID       int64  `json:"id" description:"系统生成的十位数字账号 ID"`
	Nickname string `json:"nickname" description:"用户昵称"`
	Email    string `json:"email" description:"用户绑定邮箱"`
}

// ResetPasswordReq 是找回密码（重置密码）请求体。
type ResetPasswordReq struct {
	Email       string `json:"email" binding:"required" description:"绑定邮箱地址"`
	EmailCode   string `json:"email_code" binding:"required" description:"邮箱验证码"`
	NewPassword string `json:"new_password" binding:"required" description:"新密码的 SHA-256 十六进制摘要"`
}

// ResetPasswordResp 是重置密码的响应。
type ResetPasswordResp struct{}

// SendResetPasswordCodeReq 是发送重置密码邮箱验证码的请求体。
type SendResetPasswordCodeReq struct {
	Email string `json:"email" binding:"required" description:"绑定邮箱地址"`
}

// SendResetPasswordCodeResp 是发送重置密码验证码的响应。
type SendResetPasswordCodeResp struct {
	ExpiresInSeconds int    `json:"expires_in_seconds" description:"验证码有效期，单位秒"`
	DevCode          string `json:"dev_code,omitempty" description:"开发模式下返回的验证码明文，生产环境不返回"`
}

// HandoffExchangeReq 是一次性票据兑换管理员登录态的请求体。
type HandoffExchangeReq struct {
	Ticket string `json:"ticket" binding:"required" description:"前台生成的一次性后台登录票据"`
}

// HandoffExchangeResp 是一次性票据兑换后的登录态数据。
type HandoffExchangeResp struct {
	ID       int64  `json:"id" description:"用户 ID"`
	Token    string `json:"token" description:"登录 JWT 令牌"`
	Nickname string `json:"nickname" description:"用户昵称"`
	Role     int32  `json:"role" description:"用户角色：0 读者，1 管理员"`
}

// CreateHandoffTicketReq 无请求参数。
type CreateHandoffTicketReq struct{}

// CreateHandoffTicketResp 是生成后台登录票据的响应。
type CreateHandoffTicketResp struct {
	Ticket           string `json:"ticket" description:"一次性后台登录票据"`
	ExpiresInSeconds int    `json:"expires_in_seconds" description:"票据有效期，单位秒"`
}

// SendChangeEmailCodeReq 是发送换绑邮箱验证码的请求体。
type SendChangeEmailCodeReq struct {
	Email string `json:"email" binding:"required" description:"待换绑的新邮箱地址"`
}

// SendChangeEmailCodeResp 是发送换绑邮箱验证码的响应。
type SendChangeEmailCodeResp struct {
	ExpiresInSeconds int    `json:"expires_in_seconds" description:"验证码有效期，单位秒"`
	DevCode          string `json:"dev_code,omitempty" description:"开发模式下返回的验证码明文，生产环境不返回"`
}

// ChangeEmailReq 是换绑邮箱请求体。
type ChangeEmailReq struct {
	NewEmail        string `json:"new_email" binding:"required" description:"待换绑的新邮箱地址"`
	EmailCode       string `json:"email_code" binding:"required" description:"新邮箱验证码"`
	CurrentPassword string `json:"current_password" binding:"required" description:"当前登录密码的 SHA-256 摘要"`
}

// ChangeEmailResp 是换绑邮箱响应。
type ChangeEmailResp struct {
	Email string `json:"email" description:"脱敏后的新邮箱地址"`
}

package account

// LoginReq 是登录请求体，支持使用邮箱或系统生成的数字账号 + 密码登录，并必须携带图形验证码完成人机校验。
type LoginReq struct {
	Email       string `json:"email" binding:"required" description:"登录邮箱或纯数字账号 ID"`
	Password    string `json:"password" binding:"required" description:"登录密码"`
	CaptchaID   string `json:"captcha_id" binding:"required" description:"图形验证码 ID"`
	CaptchaCode string `json:"captcha_code" binding:"required" description:"图形验证码字符"`
}

// LoginResp 是登录成功后返回的数据。
type LoginResp struct {
	ID       int64  `json:"id" description:"用户 ID，即系统生成的十位账号"`
	Token    string `json:"token" description:"登录成功后签发的 JWT 令牌"`
	Nickname string `json:"nickname" description:"用户昵称"`
	Email    string `json:"email" description:"用户绑定邮箱"`
	Role     int32  `json:"role" description:"用户角色：0 读者，1 管理员"`
}

// SendEmailCodeReq 是发送邮箱验证码的请求体。
type SendEmailCodeReq struct {
	Email       string `json:"email" binding:"required" description:"接收验证码的邮箱地址"`
	CaptchaID   string `json:"captcha_id" binding:"required" description:"图形验证码 ID"`
	CaptchaCode string `json:"captcha_code" binding:"required" description:"图形验证码字符"`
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

// ResetPasswordReq 是找回密码（重置密码）请求体。
type ResetPasswordReq struct {
	Email       string `json:"email" binding:"required" description:"绑定邮箱地址"`
	EmailCode   string `json:"email_code" binding:"required" description:"邮箱验证码"`
	NewPassword string `json:"new_password" binding:"required" description:"新登录密码"`
}

// ResetPasswordResp 是重置密码的响应。
type ResetPasswordResp struct{}

// RegisterReq 是注册请求体。
type RegisterReq struct {
	Nickname  string `json:"nickname" binding:"required" description:"用户昵称，允许重名"`
	Password  string `json:"password" binding:"required" description:"登录密码"`
	Email     string `json:"email" binding:"required" description:"注册邮箱地址"`
	EmailCode string `json:"email_code" binding:"required" description:"邮箱验证码"`
}

// RegisterResp 是注册成功后返回的数据。
type RegisterResp struct {
	ID       int64  `json:"id" description:"系统生成的十位数字账号 ID"`
	Nickname string `json:"nickname" description:"用户昵称"`
	Email    string `json:"email" description:"用户绑定邮箱"`
}

// GetCaptchaReq 无请求参数。
type GetCaptchaReq struct{}

// GetCaptchaResp 是图形验证码响应。
type GetCaptchaResp struct {
	CaptchaID        string `json:"captcha_id" description:"图形验证码 ID，提交表单时需一并携带"`
	Image            string `json:"image" description:"Base64 编码的图形验证码图片"`
	ExpiresInSeconds int    `json:"expires_in_seconds" description:"验证码有效期，单位秒"`
}

// SendResetPasswordCodeReq 是发送重置密码邮箱验证码的请求体。
type SendResetPasswordCodeReq struct {
	Email       string `json:"email" binding:"required" description:"绑定邮箱地址"`
	CaptchaID   string `json:"captcha_id" binding:"required" description:"图形验证码 ID"`
	CaptchaCode string `json:"captcha_code" binding:"required" description:"图形验证码字符"`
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
	Email    string `json:"email" description:"用户绑定邮箱"`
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
	Email       string `json:"email" binding:"required" description:"待换绑的新邮箱地址"`
	CaptchaID   string `json:"captcha_id" binding:"required" description:"图形验证码 ID"`
	CaptchaCode string `json:"captcha_code" binding:"required" description:"图形验证码字符"`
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
	CurrentPassword string `json:"current_password" binding:"required" description:"当前登录密码"`
}

// ChangeEmailResp 是换绑邮箱响应。
type ChangeEmailResp struct {
	Email string `json:"email" description:"换绑后的新邮箱地址"`
}

// DeleteAccountReq 是注销账号请求体。
type DeleteAccountReq struct {
	Password string `json:"password" binding:"required" description:"当前登录密码"`
}

// DeleteAccountResp 是注销账号响应。
type DeleteAccountResp struct{}

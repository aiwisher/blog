package admin

import (
	"blog/chat"
	"blog/dao"
	"blog/dao/model"
	"blog/helper"
	"crypto/rand"
	"math/big"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const (
	// 十位数字账号 ID 的取值范围，首位不为 0。
	accountIDMin      = int64(1_000_000_000)
	accountIDMax      = int64(9_999_999_999)
	maxNicknameLength = 30
)

// registerManagement 是注册接口的处理器集合。
type registerManagement struct{}

// RegisterManagement 是导出的单例，供 router 注册路由时引用。
var RegisterManagement registerManagement

func init() {
	RegisterManagement = registerManagement{}
}

// RegisterReq 是注册请求体：邮箱用于登录且需邮箱验证码证明归属，
// 图形验证码已在发送邮箱验证码时校验，邮箱验证码通过后即可注册。
type RegisterReq struct {
	Nickname  string `json:"nickname" binding:"required"`
	Password  string `json:"password" binding:"required"`
	Email     string `json:"email" binding:"required"`
	EmailCode string `json:"email_code" binding:"required"`
}

// RegisterResp 是注册成功后返回的数据，ID 即系统生成的十位账号。
type RegisterResp struct {
	ID       int64  `json:"id"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
}

// Register 注册新账号：校验参数、邮箱唯一性和邮箱验证码，生成唯一十位数字 ID，密码用 bcrypt 加密后入库。
// 昵称只作为展示使用，允许重名；账号之间靠系统生成的 ID 区分，登录统一使用邮箱。
// 请求示例：POST /register {"nickname":"小明","password":"123456","email":"a@b.com","email_code":"123456"}
func (r registerManagement) Register(c *gin.Context) {
	if !chat.AllowRegister(c.ClientIP()) {
		helper.Error(c, 1, "操作过于频繁，请稍后再试")
		return
	}
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "昵称、密码、邮箱和邮箱验证码不能为空")
		return
	}

	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		helper.Error(c, 1, "昵称不能为空")
		return
	}
	if utf8.RuneCountInString(nickname) > maxNicknameLength {
		helper.Error(c, 1, "昵称不能超过 30 个字")
		return
	}
	if utf8.RuneCountInString(req.Password) < 6 {
		helper.Error(c, 1, "密码长度不能少于 6 位")
		return
	}
	if len(req.Password) > 72 || utf8.RuneCountInString(req.Password) > 64 {
		helper.Error(c, 1, "密码长度不能超过 64 个字符")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmail(email) {
		helper.Error(c, 1, "请输入正确的邮箱地址")
		return
	}
	emailCode := strings.TrimSpace(req.EmailCode)
	if emailCode == "" {
		helper.Error(c, 1, "请输入邮箱验证码")
		return
	}

	// 邮箱是唯一登录账号，不能与其他账号重复绑定。
	var bound int64
	if err := dao.Db.Model(&model.User{}).Where("email = ?", email).Count(&bound).Error; err != nil {
		helper.Error(c, 1, "注册失败，请稍后重试")
		return
	}
	if bound > 0 {
		// 与验证码校验失败保持同样的提示，避免通过注册接口判断邮箱是否已注册。
		helper.Error(c, 1, "验证码错误")
		return
	}
	if msg := verifyEmailCode(email, emailCode); msg != "" {
		helper.Error(c, 1, msg)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		helper.Error(c, 1, "注册失败，请稍后重试")
		return
	}

	// 随机生成十位 ID，并与已有用户比对，重复时重新生成。
	var accountID int64
	for i := 0; i < 10; i++ {
		id, err := generateAccountID()
		if err != nil {
			helper.Error(c, 1, "注册失败，请稍后重试")
			return
		}
		var count int64
		if err := dao.Db.Model(&model.User{}).Where("id = ?", id).Count(&count).Error; err != nil {
			helper.Error(c, 1, "注册失败，请稍后重试")
			return
		}
		if count == 0 {
			accountID = id
			break
		}
	}
	if accountID == 0 {
		helper.Error(c, 1, "账号生成失败，请重试")
		return
	}

	user := model.User{
		ID:           accountID,
		Nickname:     nickname,
		Email:        email,
		PasswordHash: string(hash),
		Role:         0,
	}
	if err := dao.Db.Create(&user).Error; err != nil {
		helper.Error(c, 1, "注册失败，请稍后重试")
		return
	}
	uid := user.ID
	chat.RecordAudit(uid, "register", "user", &uid, map[string]any{"nickname": user.Nickname}, c.ClientIP())

	helper.Success(c, RegisterResp{
		ID:       user.ID,
		Nickname: user.Nickname,
		Email:    user.Email,
	}, "注册成功")
}

// generateAccountID 使用加密随机数生成 [1000000000, 9999999999] 内的十位数字。
func generateAccountID() (int64, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(accountIDMax-accountIDMin+1))
	if err != nil {
		return 0, err
	}
	return accountIDMin + n.Int64(), nil
}

package chat

import (
	"blog/dao"
	"blog/dao/model"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound    = errors.New("用户不存在")
	ErrMessageNotFound = errors.New("消息不存在或已被删除")
	ErrNotMessageOwner = errors.New("只能撤回自己的消息")
	ErrRecallExpired   = errors.New("超过 2 分钟的消息不能撤回")
	ErrSelfReport      = errors.New("不能举报自己的消息")
	ErrDuplicateReport = errors.New("你已举报过该消息")
	ErrReportNotFound  = errors.New("举报工单不存在")
	ErrReportHandled   = errors.New("举报工单已处理")
	ErrTargetAdmin     = errors.New("不能操作管理员账号")
	ErrUserNotBanned   = errors.New("该用户不在黑名单中")
	ErrUserNotMuted    = errors.New("该用户当前不在禁言中")
)

// User 是聊天室使用的用户状态快照（来自博客 user 表 + chat_user_states 扩展表）。
type User struct {
	ID             int64
	Nickname       string
	Avatar         string
	Role           int32
	TokenVersion   int
	RealNameStatus int8
	MutedUntil     *time.Time
	BannedForever  bool
	BannedUntil    *time.Time
	Deleted        bool
}

func (u *User) IsBannedAt(t time.Time) bool {
	if u.BannedForever {
		return true
	}
	return u.BannedUntil != nil && t.Before(*u.BannedUntil)
}

func (u *User) IsMutedAt(t time.Time) bool {
	return u.MutedUntil != nil && t.Before(*u.MutedUntil)
}

func (u *User) MuteRemainingMinutes(t time.Time) int {
	if u.MutedUntil == nil || !t.Before(*u.MutedUntil) {
		return 0
	}
	remaining := int(u.MutedUntil.Sub(t).Minutes())
	if remaining < 1 {
		remaining = 1
	}
	return remaining
}

// StoredMessage 是聊天消息的对外结构。
type StoredMessage struct {
	ID              int64
	UserID          int64
	Username        string
	Avatar          string
	Content         string
	ReplyToID       int64
	ReplyToUsername string
	ReplyToContent  string
	IPRegion        string
	CreatedAt       time.Time
	ClientMsgID     string
}

// ReplySnapshot 是被引用消息的展示快照，保存时固化昵称与内容，避免原消息被删除后引用失效。
type ReplySnapshot struct {
	ID       int64
	Username string
	Content  string
}

// GetReplySnapshot 读取仍然正常可见的被引用消息快照；已删除或已撤回的消息不可被引用。
func GetReplySnapshot(messageID int64) (*ReplySnapshot, error) {
	var row struct {
		ID       int64  `gorm:"column:id"`
		Username string `gorm:"column:username"`
		Content  string `gorm:"column:content"`
	}
	err := dao.Db.Table("chat_messages AS m").
		Select("m.id, COALESCE(NULLIF(u.nickname, ''), '已注销用户') AS username, m.content").
		Joins("LEFT JOIN `user` AS u ON u.id = m.user_id").
		Where("m.id = ? AND m.status = ?", messageID, model.ChatMessageStatusNormal).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrMessageNotFound
	}
	if err != nil {
		return nil, err
	}
	return &ReplySnapshot{
		ID:       row.ID,
		Username: row.Username,
		Content:  truncateRunes(strings.TrimSpace(row.Content), 120),
	}, nil
}

// LoadUserState 读取用户与聊天室扩展状态；扩展表没有记录时按默认状态处理。
func LoadUserState(uid int64) (*User, error) {
	var u model.User
	if err := dao.Db.Select("id, nickname, role").First(&u, uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	var profile model.UserProfile
	if err := dao.Db.Select("avatar").Where("user_id = ?", uid).First(&profile).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	var st model.ChatUserState
	err := dao.Db.Where("user_id = ?", uid).First(&st).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		st = model.ChatUserState{UserID: uid}
	}

	user := &User{
		ID:             u.ID,
		Nickname:       u.Nickname,
		Avatar:         profile.Avatar,
		Role:           u.Role,
		TokenVersion:   st.TokenVersion,
		RealNameStatus: st.RealNameStatus,
		MutedUntil:     st.MutedUntil,
		BannedForever:  st.BannedForever,
		BannedUntil:    st.BannedUntil,
		Deleted:        st.DeletedAt != nil && !st.DeletedAt.IsZero(),
	}
	return user, nil
}

// authStateRecord 缓存 chat_user_states 中与鉴权相关的字段，减少每个鉴权请求的数据库查询。
// 状态变更（封禁/解封/登出递增版本等）时会主动失效对应缓存，未覆盖的外部变更最多延迟 5 秒生效。
type authStateRecord struct {
	tokenVersion  int
	bannedForever bool
	bannedUntil   *time.Time
	deleted       bool
	notFound      bool
	expires       time.Time
}

const authStateCacheTTL = 5 * time.Second

var authStateCache sync.Map // map[int64]authStateRecord

func invalidateAuthState(uid int64) {
	authStateCache.Delete(uid)
}

// InvalidateAuthState 清除指定用户的鉴权状态缓存；在事务中直接改写 chat_user_states 后调用，
// 保证新状态立即生效。
func InvalidateAuthState(uid int64) {
	invalidateAuthState(uid)
}

// CheckAuthState 校验账号封禁状态与 token_version，供博客鉴权中间件与登录接口复用。
// 返回 status=0 表示正常；401 表示令牌版本失效或账号不可用；403 表示账号被封禁；500 表示系统错误。
func CheckAuthState(uid int64, ver int) (int, string) {
	now := time.Now()
	rec, ok := authStateCache.Load(uid)
	var cached authStateRecord
	if ok {
		cached = rec.(authStateRecord)
		if !now.Before(cached.expires) {
			authStateCache.Delete(uid)
			ok = false
		}
	}
	if !ok {
		var st model.ChatUserState
		err := dao.Db.Select("user_id, token_version, banned_forever, banned_until, deleted_at").Where("user_id = ?", uid).First(&st).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			cached = authStateRecord{notFound: true, expires: now.Add(authStateCacheTTL)}
		} else if err != nil {
			return http.StatusInternalServerError, "服务暂时不可用"
		} else {
			cached = authStateRecord{
				tokenVersion:  st.TokenVersion,
				bannedForever: st.BannedForever,
				bannedUntil:   st.BannedUntil,
				deleted:       st.DeletedAt != nil && !st.DeletedAt.IsZero(),
				expires:       now.Add(authStateCacheTTL),
			}
		}
		authStateCache.Store(uid, cached)
	}

	if cached.notFound {
		if ver != 0 {
			return http.StatusUnauthorized, "登录状态已失效，请重新登录"
		}
		return 0, ""
	}
	if cached.deleted {
		return http.StatusUnauthorized, "账号不可用"
	}
	if cached.bannedForever {
		return http.StatusForbidden, "账号已被永久封禁"
	}
	if cached.bannedUntil != nil && now.Before(*cached.bannedUntil) {
		return http.StatusForbidden, fmt.Sprintf("账号已被封禁，解除时间：%s", cached.bannedUntil.Format("2006-01-02 15:04"))
	}
	if cached.tokenVersion != ver {
		return http.StatusUnauthorized, "登录状态已失效，请重新登录"
	}
	return 0, ""
}

// GetTokenVersion 读取用户的聊天室令牌版本，没有扩展状态时返回 0。
func GetTokenVersion(uid int64) int {
	var st model.ChatUserState
	if err := dao.Db.Select("user_id, token_version").Where("user_id = ?", uid).First(&st).Error; err != nil {
		return 0
	}
	return st.TokenVersion
}

// RecordAudit 写入审计日志；失败只记录到标准日志，不影响主流程。
func RecordAudit(actorID int64, action, targetType string, targetID *int64, detail map[string]any, ip string) {
	payload := "{}"
	if len(detail) > 0 {
		if data, err := json.Marshal(detail); err == nil {
			payload = string(data)
		}
	}
	entry := model.ChatAuditLog{
		ActorID:    actorID,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Detail:     payload,
		IP:         truncateRunes(ip, 64),
	}
	if err := dao.Db.Create(&entry).Error; err != nil {
		log.Printf("写入聊天室审计日志失败: %v", err)
	}
}

// RecordModeration 写入内容审核/处置记录。
func RecordModeration(userID int64, messageID *int64, source, action, detail string) {
	entry := model.ChatModerationLog{
		UserID:    userID,
		MessageID: messageID,
		Source:    source,
		Action:    action,
		Detail:    truncateRunes(detail, 255),
	}
	if err := dao.Db.Create(&entry).Error; err != nil {
		log.Printf("写入聊天室审核记录失败: %v", err)
	}
}

// SaveMessage 落库一条消息。duplicate=true 表示同一用户重复的 client_msg_id，按重发忽略。
func SaveMessage(user *User, clientMsgID, content, ipRegion string, reply *ReplySnapshot) (StoredMessage, bool, error) {
	if clientMsgID != "" {
		var existing model.ChatMessage
		err := dao.Db.Select("id").Where("user_id = ? AND client_msg_id = ?", user.ID, clientMsgID).First(&existing).Error
		if err == nil {
			return StoredMessage{}, true, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return StoredMessage{}, false, err
		}
	}

	var clientIDPtr *string
	if clientMsgID != "" {
		cid := clientMsgID
		clientIDPtr = &cid
	}
	record := model.ChatMessage{
		UserID:      user.ID,
		ClientMsgID: clientIDPtr,
		Content:     content,
		Status:      model.ChatMessageStatusNormal,
		IPRegion:    ipRegion,
		CreatedAt:   time.Now(),
	}
	if reply != nil {
		record.ReplyToID = reply.ID
		record.ReplyToUser = reply.Username
		record.ReplyToText = reply.Content
	}
	if err := dao.Db.Create(&record).Error; err != nil {
		if isDuplicateErr(err) {
			return StoredMessage{}, true, nil
		}
		return StoredMessage{}, false, err
	}

	return StoredMessage{
		ID:              record.ID,
		UserID:          user.ID,
		Username:        user.Nickname,
		Avatar:          user.Avatar,
		Content:         record.Content,
		ReplyToID:       record.ReplyToID,
		ReplyToUsername: record.ReplyToUser,
		ReplyToContent:  record.ReplyToText,
		IPRegion:        record.IPRegion,
		CreatedAt:       record.CreatedAt,
	}, false, nil
}

type messageRow struct {
	ID              int64     `gorm:"column:id"`
	UserID          int64     `gorm:"column:user_id"`
	Username        string    `gorm:"column:username"`
	Avatar          string    `gorm:"column:avatar"`
	Content         string    `gorm:"column:content"`
	ReplyToID       int64     `gorm:"column:reply_to_id"`
	ReplyToUsername string    `gorm:"column:reply_to_username"`
	ReplyToContent  string    `gorm:"column:reply_to_content"`
	IPRegion        string    `gorm:"column:ip_region"`
	CreatedAt       time.Time `gorm:"column:created_at"`
}

func queryMessages(baseQuery func(*gorm.DB) *gorm.DB, order string, limit int) ([]StoredMessage, error) {
	var rows []messageRow
	query := dao.Db.Table("chat_messages AS m").
		Select("m.id, m.user_id, COALESCE(NULLIF(u.nickname, ''), '已注销用户') AS username, "+
			"COALESCE(p.avatar, '') AS avatar, m.content, "+
			"m.reply_to_id, m.reply_to_username, m.reply_to_content, m.ip_region, m.created_at").
		Joins("LEFT JOIN `user` AS u ON u.id = m.user_id").
		Joins("LEFT JOIN user_profile AS p ON p.user_id = m.user_id").
		Where("m.status = ?", model.ChatMessageStatusNormal)
	query = baseQuery(query)
	if err := query.Order(order).Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	list := make([]StoredMessage, 0, len(rows))
	for _, row := range rows {
		list = append(list, StoredMessage{
			ID:              row.ID,
			UserID:          row.UserID,
			Username:        row.Username,
			Avatar:          row.Avatar,
			Content:         row.Content,
			ReplyToID:       row.ReplyToID,
			ReplyToUsername: row.ReplyToUsername,
			ReplyToContent:  row.ReplyToContent,
			IPRegion:        row.IPRegion,
			CreatedAt:       row.CreatedAt,
		})
	}
	return list, nil
}

// QueryHistory 按 before_id 向前分页查询正常消息，返回按 id 升序排列的一页。
func QueryHistory(beforeID int64, limit int) ([]StoredMessage, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > MaxHistoryLimit {
		limit = MaxHistoryLimit
	}
	list, err := queryMessages(func(q *gorm.DB) *gorm.DB {
		if beforeID > 0 {
			return q.Where("m.id < ?", beforeID)
		}
		return q
	}, "m.id DESC", limit)
	if err != nil {
		return nil, err
	}
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	return list, nil
}

// QueryMessagesAfter 查询 id > lastID 的正常消息，用于断线重连后 sync 补发。
func QueryMessagesAfter(lastID int64, limit int) ([]StoredMessage, error) {
	if limit <= 0 || limit > MaxSyncMessages {
		limit = MaxSyncMessages
	}
	return queryMessages(func(q *gorm.DB) *gorm.DB {
		return q.Where("m.id > ?", lastID)
	}, "m.id ASC", limit)
}

// RecallMessage 由消息发送者本人在发送后 2 分钟内撤回消息：
// 消息标记为已删除（不再出现在历史和补发中），并同步改写引用该消息的引用快照内容。
func RecallMessage(messageID, userID int64) error {
	var msg model.ChatMessage
	if err := dao.Db.Select("id, user_id, status, created_at").First(&msg, messageID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrMessageNotFound
		}
		return err
	}
	if msg.Status != model.ChatMessageStatusNormal {
		return ErrMessageNotFound
	}
	if msg.UserID != userID {
		return ErrNotMessageOwner
	}
	if time.Since(msg.CreatedAt) > RecallWindow {
		return ErrRecallExpired
	}

	err := dao.Db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&model.ChatMessage{}).
			Where("id = ? AND user_id = ? AND status = ?", messageID, userID, model.ChatMessageStatusNormal).
			Update("status", model.ChatMessageStatusDeleted)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrMessageNotFound
		}
		return tx.Model(&model.ChatMessage{}).
			Where("reply_to_id = ?", messageID).
			Update("reply_to_content", "该消息已撤回").Error
	})
	if err != nil {
		return err
	}
	RecordModeration(userID, &messageID, "self", "recall", "用户撤回消息")
	return nil
}

// CreateReport 创建举报工单。
func CreateReport(messageID, reporterID int64, reason string) (int64, error) {
	var msg model.ChatMessage
	if err := dao.Db.Select("id, user_id, status").First(&msg, messageID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, ErrMessageNotFound
		}
		return 0, err
	}
	if msg.Status != model.ChatMessageStatusNormal {
		return 0, ErrMessageNotFound
	}
	if msg.UserID == reporterID {
		return 0, ErrSelfReport
	}
	report := model.ChatReport{
		MessageID:  messageID,
		ReporterID: reporterID,
		Reason:     reason,
		Status:     model.ChatReportStatusPending,
		CreatedAt:  time.Now(),
	}
	if err := dao.Db.Create(&report).Error; err != nil {
		if isDuplicateErr(err) {
			return 0, ErrDuplicateReport
		}
		return 0, err
	}
	return report.ID, nil
}

// ReportItem 是管理端举报工单列表条目。
type ReportItem struct {
	ID              int64      `json:"id"`
	MessageID       int64      `json:"message_id"`
	ReporterID      int64      `json:"reporter_id"`
	Reason          string     `json:"reason"`
	Status          int8       `json:"status"`
	HandledBy       *int64     `json:"handled_by"`
	HandledAt       *time.Time `json:"handled_at"`
	CreatedAt       time.Time  `json:"created_at"`
	MessageContent  string     `json:"message_content"`
	MessageUsername string     `json:"message_username"`
	MessageStatus   int8       `json:"message_status"`
	MessageUserID   int64      `json:"message_user_id"`
}

func ListReports(status int8, limit int) ([]ReportItem, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	items := make([]ReportItem, 0)
	query := dao.Db.Table("chat_reports AS r").
		Select("r.id, r.message_id, r.reporter_id, r.reason, r.status, r.handled_by, r.handled_at, r.created_at, " +
			"COALESCE(m.content, '') AS message_content, " +
			"COALESCE(NULLIF(u.nickname, ''), '已注销用户') AS message_username, " +
			"COALESCE(m.status, 0) AS message_status, COALESCE(m.user_id, 0) AS message_user_id").
		Joins("LEFT JOIN chat_messages AS m ON m.id = r.message_id").
		Joins("LEFT JOIN `user` AS u ON u.id = m.user_id")
	if status >= 0 {
		query = query.Where("r.status = ?", status)
	}
	if err := query.Order("r.id DESC").Limit(limit).Scan(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func loadTargetUser(userID int64) (*User, error) {
	user, err := LoadUserState(userID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func setStateUpdates(userID int64, updates map[string]any) error {
	return setStateUpdatesTx(dao.Db, userID, updates)
}

func setStateUpdatesTx(db *gorm.DB, userID int64, updates map[string]any) error {
	updates["updated_at"] = time.Now()
	res := db.Model(&model.ChatUserState{}).Where("user_id = ?", userID).Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected > 0 {
		invalidateAuthState(userID)
		return nil
	}
	state := model.ChatUserState{UserID: userID, UpdatedAt: time.Now()}
	if v, ok := updates["muted_until"].(time.Time); ok {
		state.MutedUntil = &v
	}
	if v, ok := updates["banned_until"].(time.Time); ok {
		state.BannedUntil = &v
	}
	if v, ok := updates["token_version"].(int); ok {
		state.TokenVersion = v
	}
	if err := db.Create(&state).Error; err != nil {
		if isDuplicateErr(err) {
			if err := db.Model(&model.ChatUserState{}).Where("user_id = ?", userID).Updates(updates).Error; err != nil {
				return err
			}
			invalidateAuthState(userID)
			return nil
		}
		return err
	}
	invalidateAuthState(userID)
	return nil
}

// MuteUser 禁言用户并记录审计/审核日志。
func MuteUser(userID int64, minutes int, adminID int64, ip, source string, messageID *int64, detail string) (time.Time, error) {
	if minutes < 1 || minutes > 43200 {
		return time.Time{}, fmt.Errorf("禁言时长需在 1~43200 分钟之间")
	}
	target, err := loadTargetUser(userID)
	if err != nil {
		return time.Time{}, err
	}
	if target.Role == 1 {
		return time.Time{}, ErrTargetAdmin
	}
	until := time.Now().Add(time.Duration(minutes) * time.Minute)
	if err := setStateUpdates(userID, map[string]any{"muted_until": until}); err != nil {
		return time.Time{}, err
	}
	RecordAudit(adminID, "mute", "user", &userID, map[string]any{
		"minutes":     minutes,
		"source":      source,
		"muted_until": until.Format(time.RFC3339),
	}, ip)
	if detail == "" {
		detail = fmt.Sprintf("禁言 %d 分钟", minutes)
	}
	RecordModeration(userID, messageID, source, "mute", detail)
	return until, nil
}

// BanUser 封禁用户：写入封禁状态并递增 token_version，使旧 JWT 立即失效。
// permanent=true 表示永久封禁（忽略 hours）；否则 hours 需在 1~8760 之间。
func BanUser(userID int64, hours int, permanent bool, reason string, adminID int64, ip string) (*time.Time, error) {
	if !permanent && (hours < 1 || hours > 8760) {
		return nil, fmt.Errorf("封禁时长需在 1~8760 小时之间")
	}
	target, err := loadTargetUser(userID)
	if err != nil {
		return nil, err
	}
	if target.Role == 1 {
		return nil, ErrTargetAdmin
	}
	now := time.Now()
	reason = truncateRunes(strings.TrimSpace(reason), 200)
	var until *time.Time
	if !permanent {
		t := now.Add(time.Duration(hours) * time.Hour)
		until = &t
	}

	updates := map[string]any{
		"banned_forever": permanent,
		"banned_at":      now,
		"ban_reason":     reason,
		"token_version":  gorm.Expr("token_version + 1"),
		"updated_at":     now,
	}
	if until != nil {
		updates["banned_until"] = *until
	} else {
		updates["banned_until"] = nil
	}
	res := dao.Db.Model(&model.ChatUserState{}).Where("user_id = ?", userID).Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		state := model.ChatUserState{
			UserID:        userID,
			BannedForever: permanent,
			BannedUntil:   until,
			BannedAt:      &now,
			BanReason:     reason,
			TokenVersion:  1,
			UpdatedAt:     now,
		}
		if err := dao.Db.Create(&state).Error; err != nil {
			if isDuplicateErr(err) {
				if err := dao.Db.Model(&model.ChatUserState{}).Where("user_id = ?", userID).Updates(updates).Error; err != nil {
					return nil, err
				}
			} else {
				return nil, err
			}
		}
	}
	invalidateAuthState(userID)

	detail := map[string]any{
		"hours":     hours,
		"permanent": permanent,
		"reason":    reason,
	}
	modDetail := fmt.Sprintf("封禁 %d 小时", hours)
	if permanent {
		detail["banned_until"] = "永久"
		modDetail = "永久封禁"
	} else {
		detail["banned_until"] = until.Format(time.RFC3339)
	}
	if reason != "" {
		modDetail += "：" + reason
	}
	RecordAudit(adminID, "ban", "user", &userID, detail, ip)
	RecordModeration(userID, nil, "manual", "mute", modDetail)
	return until, nil
}

// BannedUserItem 是后台黑名单条目。
type BannedUserItem struct {
	UserID        int64      `gorm:"column:user_id" json:"user_id"`
	Username      string     `gorm:"column:username" json:"username"`
	BannedForever bool       `gorm:"column:banned_forever" json:"banned_forever"`
	BannedUntil   *time.Time `gorm:"column:banned_until" json:"banned_until"`
	BannedAt      *time.Time `gorm:"column:banned_at" json:"banned_at"`
	BanReason     string     `gorm:"column:ban_reason" json:"ban_reason"`
}

// ListBannedUsers 查询当前生效的聊天室黑名单（永久封禁 + 未到期的限时封禁）。
func ListBannedUsers(limit int) ([]BannedUserItem, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	items := make([]BannedUserItem, 0)
	now := time.Now()
	err := dao.Db.Table("chat_user_states AS s").
		Select("s.user_id, COALESCE(NULLIF(u.nickname, ''), '已注销用户') AS username, s.banned_forever, s.banned_until, s.banned_at, s.ban_reason").
		Joins("LEFT JOIN `user` AS u ON u.id = s.user_id").
		Where("s.banned_forever = ? OR (s.banned_until IS NOT NULL AND s.banned_until > ?)", true, now).
		Order("s.banned_at DESC, s.user_id DESC").
		Limit(limit).
		Scan(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// UnbanUser 解除封禁（移出黑名单）。解除后用户需重新登录获取新版本令牌。
func UnbanUser(userID int64, adminID int64, ip string) error {
	if _, err := loadTargetUser(userID); err != nil {
		return err
	}
	res := dao.Db.Model(&model.ChatUserState{}).Where("user_id = ?", userID).Updates(map[string]any{
		"banned_forever": false,
		"banned_until":   nil,
		"banned_at":      nil,
		"ban_reason":     "",
		"updated_at":     time.Now(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrUserNotBanned
	}
	invalidateAuthState(userID)
	RecordAudit(adminID, "unban", "user", &userID, nil, ip)
	return nil
}

// MutedUserItem 是后台禁言名单条目。
type MutedUserItem struct {
	UserID     int64      `gorm:"column:user_id" json:"user_id"`
	Username   string     `gorm:"column:username" json:"username"`
	MutedUntil *time.Time `gorm:"column:muted_until" json:"muted_until"`
}

// ListMutedUsers 查询当前仍在禁言中的用户。
func ListMutedUsers(limit int) ([]MutedUserItem, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	items := make([]MutedUserItem, 0)
	err := dao.Db.Table("chat_user_states AS s").
		Select("s.user_id, COALESCE(NULLIF(u.nickname, ''), '已注销用户') AS username, s.muted_until").
		Joins("LEFT JOIN `user` AS u ON u.id = s.user_id").
		Where("s.muted_until IS NOT NULL AND s.muted_until > ?", time.Now()).
		Order("s.muted_until ASC, s.user_id ASC").
		Limit(limit).
		Scan(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}

// UnmuteUser 解除禁言并发送审计日志。
func UnmuteUser(userID int64, adminID int64, ip string) error {
	if _, err := loadTargetUser(userID); err != nil {
		return err
	}
	res := dao.Db.Model(&model.ChatUserState{}).
		Where("user_id = ? AND muted_until IS NOT NULL AND muted_until > ?", userID, time.Now()).
		Updates(map[string]any{
			"muted_until": nil,
			"updated_at":  time.Now(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrUserNotMuted
	}
	RecordAudit(adminID, "unmute", "user", &userID, nil, ip)
	RecordModeration(userID, nil, "manual", "unmute", "管理员解除禁言")
	return nil
}

const globalSettingID = 1

// GetChatSetting 读取聊天室全局设置，不存在时返回默认关闭状态。
func GetChatSetting() (*model.ChatSetting, error) {
	var setting model.ChatSetting
	err := dao.Db.Where("id = ?", globalSettingID).First(&setting).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &model.ChatSetting{ID: globalSettingID}, nil
	}
	if err != nil {
		return nil, err
	}
	return &setting, nil
}

// GetGlobalMuted 返回是否开启全员禁言。
func GetGlobalMuted() (bool, error) {
	var setting model.ChatSetting
	err := dao.Db.Select("id, global_muted").Where("id = ?", globalSettingID).First(&setting).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return setting.GlobalMuted, nil
}

// SetGlobalMuted 开启/关闭全员禁言并写入审计日志。
func SetGlobalMuted(enabled bool, adminID int64, ip string) (*model.ChatSetting, error) {
	now := time.Now()
	updates := map[string]any{
		"global_muted": enabled,
		"updated_by":   adminID,
		"updated_at":   now,
	}
	res := dao.Db.Model(&model.ChatSetting{}).Where("id = ?", globalSettingID).Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		setting := model.ChatSetting{
			ID:          globalSettingID,
			GlobalMuted: enabled,
			UpdatedBy:   adminID,
			UpdatedAt:   now,
		}
		if err := dao.Db.Create(&setting).Error; err != nil {
			if isDuplicateErr(err) {
				if err := dao.Db.Model(&model.ChatSetting{}).Where("id = ?", globalSettingID).Updates(updates).Error; err != nil {
					return nil, err
				}
			} else {
				return nil, err
			}
		}
	}
	action := "global_mute_off"
	if enabled {
		action = "global_mute_on"
	}
	RecordAudit(adminID, action, "chat", nil, map[string]any{"global_muted": enabled}, ip)
	return &model.ChatSetting{
		ID:          globalSettingID,
		GlobalMuted: enabled,
		UpdatedBy:   adminID,
		UpdatedAt:   now,
	}, nil
}

// IncrementTokenVersion 递增令牌版本（登出时使用）。
func IncrementTokenVersion(userID int64) error {
	res := dao.Db.Model(&model.ChatUserState{}).Where("user_id = ?", userID).Updates(map[string]any{
		"token_version": gorm.Expr("token_version + 1"),
		"updated_at":    time.Now(),
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		state := model.ChatUserState{UserID: userID, TokenVersion: 1, UpdatedAt: time.Now()}
		if err := dao.Db.Create(&state).Error; err != nil && !isDuplicateErr(err) {
			return err
		}
	}
	invalidateAuthState(userID)
	return nil
}

// SoftDeleteMessage 软删除消息（status=0，保留证据）并记录审计与审核日志。
func SoftDeleteMessage(messageID, adminID int64, ip, source string, reportID *int64) error {
	var msg model.ChatMessage
	if err := dao.Db.Select("id, user_id, status").First(&msg, messageID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrMessageNotFound
		}
		return err
	}
	if err := dao.Db.Model(&model.ChatMessage{}).Where("id = ?", messageID).Update("status", model.ChatMessageStatusDeleted).Error; err != nil {
		return err
	}
	detail := map[string]any{"message_id": messageID}
	if reportID != nil {
		detail["report_id"] = *reportID
	}
	RecordAudit(adminID, "delete_msg", "message", &messageID, detail, ip)
	RecordModeration(msg.UserID, &messageID, source, "delete", "管理员删除违规消息")
	return nil
}

// ReportHandleResult 是处理举报工单后的返回信息。
type ReportHandleResult struct {
	ReportID         int64
	Action           string
	DeletedMessageID int64
	MutedUserID      int64
	MutedUntil       *time.Time
	MutedMinutes     int
}

// HandleReport 处理举报工单：delete 删除消息，mute 禁言被举报人，dismiss 驳回。
// 消息/用户状态与工单状态在同一事务内更新，避免出现消息已删但工单仍待处理的不一致。
func HandleReport(reportID, adminID int64, action string, minutes int, ip string) (*ReportHandleResult, error) {
	var report model.ChatReport
	if err := dao.Db.First(&report, reportID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrReportNotFound
		}
		return nil, err
	}
	if report.Status != model.ChatReportStatusPending {
		return nil, ErrReportHandled
	}

	result := &ReportHandleResult{ReportID: report.ID, Action: action}
	now := time.Now()
	nextStatus := model.ChatReportStatusHandled
	var messageUserID int64
	var mutedUntil time.Time

	err := dao.Db.Transaction(func(tx *gorm.DB) error {
		switch action {
		case "delete":
			var msg model.ChatMessage
			if err := tx.Select("id, user_id").First(&msg, report.MessageID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrMessageNotFound
				}
				return err
			}
			if err := tx.Model(&model.ChatMessage{}).Where("id = ?", report.MessageID).
				Update("status", model.ChatMessageStatusDeleted).Error; err != nil {
				return err
			}
			messageUserID = msg.UserID
			result.DeletedMessageID = report.MessageID
		case "mute":
			var msg model.ChatMessage
			if err := tx.Select("id, user_id").First(&msg, report.MessageID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrMessageNotFound
				}
				return err
			}
			var target model.User
			if err := tx.Select("id, role").First(&target, msg.UserID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrUserNotFound
				}
				return err
			}
			if target.Role == 1 {
				return ErrTargetAdmin
			}
			if minutes <= 0 {
				minutes = 60
			}
			if minutes > 43200 {
				minutes = 43200
			}
			mutedUntil = now.Add(time.Duration(minutes) * time.Minute)
			if err := setStateUpdatesTx(tx, msg.UserID, map[string]any{"muted_until": mutedUntil}); err != nil {
				return err
			}
			result.MutedUserID = msg.UserID
			result.MutedUntil = &mutedUntil
			result.MutedMinutes = minutes
		case "dismiss":
			nextStatus = model.ChatReportStatusDismissed
		default:
			return fmt.Errorf("不支持的处置动作")
		}

		res := tx.Model(&model.ChatReport{}).
			Where("id = ? AND status = ?", report.ID, model.ChatReportStatusPending).
			Updates(map[string]any{
				"status":     nextStatus,
				"handled_by": adminID,
				"handled_at": now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrReportHandled
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 事务提交成功后再写审计与审核日志（日志失败不影响已完成的处置）。
	switch action {
	case "delete":
		RecordAudit(adminID, "delete_msg", "message", &report.MessageID, map[string]any{
			"message_id": report.MessageID,
			"report_id":  report.ID,
		}, ip)
		RecordModeration(messageUserID, &report.MessageID, "report", "delete", "管理员删除违规消息")
	case "mute":
		RecordAudit(adminID, "mute", "user", &result.MutedUserID, map[string]any{
			"minutes":     result.MutedMinutes,
			"source":      "report",
			"muted_until": mutedUntil.Format(time.RFC3339),
		}, ip)
		RecordModeration(result.MutedUserID, &report.MessageID, "report", "mute", "举报核实：禁言处理")
	}

	detail := map[string]any{
		"report_id":  report.ID,
		"message_id": report.MessageID,
		"action":     action,
	}
	if result.MutedUserID > 0 {
		detail["muted_user_id"] = result.MutedUserID
		detail["minutes"] = result.MutedMinutes
	}
	RecordAudit(adminID, "handle_report", "report", &report.ID, detail, ip)
	return result, nil
}

// AdminUserItem 是后台「全部用户」列表条目。
type AdminUserItem struct {
	UserID        int64      `gorm:"column:user_id" json:"user_id"`
	Username      string     `gorm:"column:username" json:"username"`
	Email         string     `gorm:"column:email" json:"email"`
	Role          int32      `gorm:"column:role" json:"role"`
	CreatedAt     time.Time  `gorm:"column:created_at" json:"created_at"`
	BannedForever bool       `gorm:"column:banned_forever" json:"banned_forever"`
	BannedUntil   *time.Time `gorm:"column:banned_until" json:"banned_until"`
	BannedAt      *time.Time `gorm:"column:banned_at" json:"banned_at"`
	BanReason     string     `gorm:"column:ban_reason" json:"ban_reason"`
	MutedUntil    *time.Time `gorm:"column:muted_until" json:"muted_until"`
}

// ListAdminUsers 分页查询全部用户账号及封禁/禁言状态。
// status: -1 全部，0 正常，1 禁言中，2 封禁中。
func ListAdminUsers(keyword string, status int8, page, pageSize int) ([]AdminUserItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	kw := strings.TrimSpace(keyword)
	like := "%" + escapeLike(kw) + "%"
	now := time.Now()

	build := func() *gorm.DB {
		query := dao.Db.Table("`user` AS u").
			Joins("LEFT JOIN chat_user_states AS s ON s.user_id = u.id")
		if kw != "" {
			if idValue, err := strconv.ParseInt(kw, 10, 64); err == nil && idValue > 0 {
				query = query.Where("(u.id = ? OR u.nickname LIKE ? OR u.email LIKE ?)", idValue, like, like)
			} else {
				query = query.Where("(u.nickname LIKE ? OR u.email LIKE ?)", like, like)
			}
		}
		switch status {
		case 0:
			query = query.Where("(s.user_id IS NULL OR ((s.banned_forever = 0 OR s.banned_forever IS NULL) AND (s.banned_until IS NULL OR s.banned_until <= ?) AND (s.muted_until IS NULL OR s.muted_until <= ?)))", now, now)
		case 1:
			query = query.Where("s.muted_until IS NOT NULL AND s.muted_until > ?", now)
		case 2:
			query = query.Where("(s.banned_forever = 1 OR (s.banned_until IS NOT NULL AND s.banned_until > ?))", now)
		}
		return query
	}

	var total int64
	if err := build().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	items := make([]AdminUserItem, 0)
	err := build().
		Select("u.id AS user_id, u.nickname AS username, u.email, u.role, u.created_at, " +
			"COALESCE(s.banned_forever, 0) AS banned_forever, s.banned_until, s.banned_at, " +
			"COALESCE(s.ban_reason, '') AS ban_reason, s.muted_until").
		Order("u.id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Scan(&items).Error
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// UserCommentItem 是后台查看用户最近评论的条目。
type UserCommentItem struct {
	ID           int64     `gorm:"column:id" json:"id"`
	ArticleID    int64     `gorm:"column:article_id" json:"article_id"`
	ArticleTitle string    `gorm:"column:article_title" json:"article_title"`
	Content      string    `gorm:"column:content" json:"content"`
	Status       int8      `gorm:"column:status" json:"status"`
	AIStatus     int8      `gorm:"column:ai_status" json:"ai_status"`
	AIReason     string    `gorm:"column:ai_reason" json:"ai_reason"`
	CreatedAt    time.Time `gorm:"column:created_at" json:"created_at"`
}

// ListUserComments 查询指定用户最近发表的评论（含待审/已发布/已驳回）。
func ListUserComments(userID int64, limit int) ([]UserCommentItem, int64, error) {
	if limit <= 0 {
		limit = 30
	}
	if limit > 100 {
		limit = 100
	}
	build := func() *gorm.DB {
		return dao.Db.Table(model.TableNameComment+" AS c").
			Joins("LEFT JOIN article AS a ON a.id = c.article_id").
			Where("c.user_id = ?", userID)
	}
	var total int64
	if err := build().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	items := make([]UserCommentItem, 0)
	err := build().
		Select("c.id, c.article_id, COALESCE(a.title, '') AS article_title, c.content, c.status, c.ai_status, c.ai_reason, c.created_at").
		Order("c.id DESC").
		Limit(limit).
		Scan(&items).Error
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func isDuplicateErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Duplicate entry") || strings.Contains(msg, "1062")
}

// AdminMessageItem 是后台消息管理列表条目。
type AdminMessageItem struct {
	ID        int64     `gorm:"column:id" json:"id"`
	UserID    int64     `gorm:"column:user_id" json:"user_id"`
	Username  string    `gorm:"column:username" json:"username"`
	Content   string    `gorm:"column:content" json:"content"`
	Status    int8      `gorm:"column:status" json:"status"`
	IPRegion  string    `gorm:"column:ip_region" json:"ip_region"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func escapeLike(value string) string {
	return strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(value)
}

// ListAdminMessages 后台分页查询聊天消息，可按状态、关键词（内容/昵称）与用户ID筛选。
func ListAdminMessages(keyword string, status int8, userID int64, page, pageSize int) ([]AdminMessageItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	kw := strings.TrimSpace(keyword)
	like := "%" + escapeLike(kw) + "%"

	build := func() *gorm.DB {
		query := dao.Db.Table("chat_messages AS m").
			Joins("LEFT JOIN `user` AS u ON u.id = m.user_id")
		if status >= 0 {
			query = query.Where("m.status = ?", status)
		}
		if userID > 0 {
			query = query.Where("m.user_id = ?", userID)
		}
		if kw != "" {
			query = query.Where("(m.content LIKE ? OR u.nickname LIKE ?)", like, like)
		}
		return query
	}

	var total int64
	if err := build().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	items := make([]AdminMessageItem, 0)
	err := build().
		Select("m.id, m.user_id, COALESCE(NULLIF(u.nickname, ''), '已注销用户') AS username, m.content, m.status, m.ip_region, m.created_at").
		Order("m.id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Scan(&items).Error
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ChatStats 是后台聊天室概览统计。
type ChatStats struct {
	TotalMessages   int64
	TodayMessages   int64
	NormalMessages  int64
	DeletedMessages int64
	TotalReports    int64
	PendingReports  int64
	MutedUsers      int64
	BannedUsers     int64
}

// GetChatStats 统计消息、举报与用户处置数量。
func GetChatStats() (*ChatStats, error) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	stats := &ChatStats{}
	queries := []struct {
		dest  *int64
		model any
		where string
		args  []any
	}{
		{&stats.TotalMessages, &model.ChatMessage{}, "", nil},
		{&stats.TodayMessages, &model.ChatMessage{}, "created_at >= ?", []any{startOfDay}},
		{&stats.NormalMessages, &model.ChatMessage{}, "status = ?", []any{model.ChatMessageStatusNormal}},
		{&stats.DeletedMessages, &model.ChatMessage{}, "status = ?", []any{model.ChatMessageStatusDeleted}},
		{&stats.TotalReports, &model.ChatReport{}, "", nil},
		{&stats.PendingReports, &model.ChatReport{}, "status = ?", []any{model.ChatReportStatusPending}},
		{&stats.MutedUsers, &model.ChatUserState{}, "muted_until IS NOT NULL AND muted_until > ?", []any{now}},
		{&stats.BannedUsers, &model.ChatUserState{}, "banned_forever = ? OR (banned_until IS NOT NULL AND banned_until > ?)", []any{true, now}},
	}
	for _, query := range queries {
		db := dao.Db.Model(query.model)
		if query.where != "" {
			db = db.Where(query.where, query.args...)
		}
		if err := db.Count(query.dest).Error; err != nil {
			return nil, err
		}
	}
	return stats, nil
}

func truncateRunes(value string, max int) string {
	if max <= 0 || utf8.RuneCountInString(value) <= max {
		return value
	}
	runes := []rune(value)
	return string(runes[:max])
}

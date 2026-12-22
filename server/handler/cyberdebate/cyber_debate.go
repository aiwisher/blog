package cyberdebate

import (
	api "blog/api/cyberdebate"
	"blog/dao/auth"
	"blog/dao/model"
	"blog/handler/chat"
	"blog/helper"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

// ListCyberDebates 返回最近的赛博斗蛐蛐比赛列表：GET /cyber-debates?limit=50
// 公开列表过滤草稿；登录用户可额外看到自己（管理员可看到全部）的草稿。
func (handler) ListCyberDebates(c *gin.Context) {
	var req api.ListCyberDebatesReq
	req.Limit, _ = strconv.Atoi(strings.TrimSpace(c.Query("limit")))
	viewerID, isAdmin := viewerIdentity(c)
	list, err := ListDebates(req.Limit, viewerID, isAdmin)
	if err != nil {
		helper.Error(c, 1, "读取比赛列表失败")
		return
	}
	items := make([]api.CyberDebateItem, 0, len(list))
	for i := range list {
		list[i].IsOwner = viewerID > 0 && list[i].UserID == viewerID
		items = append(items, toCyberDebateItem(&list[i]))
	}
	helper.Success(c, api.ListCyberDebatesResp{List: items}, "ok")
}

// CreateCyberDebate 创建一场草稿状态的比赛：POST /cyber-debates（需要登录）
func (handler) CreateCyberDebate(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		return
	}
	var req api.CreateCyberDebateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		helper.Error(c, 1, "请求格式错误")
		return
	}

	motion := strings.TrimSpace(req.Motion)
	if motion == "" {
		helper.Error(c, 1, "请填写辩题")
		return
	}
	if utf8.RuneCountInString(motion) > 300 {
		helper.Error(c, 1, "辩题不能超过 300 字")
		return
	}
	format := strings.TrimSpace(req.Format)
	if format == "" {
		format = model.CyberDebateFormatStandard
	}
	if format != model.CyberDebateFormatStandard && format != model.CyberDebateFormatQuick {
		helper.Error(c, 1, "不支持的赛制")
		return
	}
	proStance := strings.TrimSpace(req.ProStance)
	if proStance == "" {
		proStance = "支持该辩题所表达的立场：" + motion
	}
	if utf8.RuneCountInString(proStance) > 300 {
		helper.Error(c, 1, "正方立场不能超过 300 字")
		return
	}
	conStance := strings.TrimSpace(req.ConStance)
	if conStance == "" {
		conStance = "反对该辩题所表达的立场：" + motion
	}
	if utf8.RuneCountInString(conStance) > 300 {
		helper.Error(c, 1, "反方立场不能超过 300 字")
		return
	}

	settings := LoadSettings()
	if !settings.Enabled {
		helper.Error(c, 1, "赛博斗蛐蛐功能暂未开放")
		return
	}
	if moderateDebateInputs(info.UID, motion, proStance, conStance) {
		helper.Error(c, 1, "辩题或立场包含违规内容，请修改后再提交")
		return
	}
	draftCount, err := CountDraftsByUser(info.UID)
	if err != nil {
		helper.Error(c, 1, "创建比赛失败")
		return
	}
	if draftCount >= int64(settings.MaxDraftsPerUser) {
		helper.Error(c, 1, fmt.Sprintf("草稿数量已达上限（%d 个），请先删除不用的草稿", settings.MaxDraftsPerUser))
		return
	}

	id, err := newCyberDebateID()
	if err != nil {
		helper.Error(c, 1, "生成比赛编号失败")
		return
	}
	d := &model.CyberDebate{
		ID:        id,
		UserID:    info.UID,
		IsOwner:   true,
		Motion:    motion,
		ProStance: proStance,
		ConStance: conStance,
		Format:    format,
		Status:    model.CyberDebateStatusDraft,
		CreatedAt: time.Now(),
	}
	if err := CreateDebate(d); err != nil {
		helper.Error(c, 1, "创建比赛失败")
		return
	}
	helper.Success(c, api.CreateCyberDebateResp(toCyberDebateItem(d)), "创建成功")
}

// GetCyberDebate 返回比赛详情及全部消息：GET /cyber-debates/:id
func (handler) GetCyberDebate(c *gin.Context) {
	var req api.GetCyberDebateReq
	req.ID = strings.TrimSpace(c.Param("id"))
	id := req.ID
	d, err := GetDebate(id)
	if errors.Is(err, ErrNotFound) {
		helper.Error(c, 1, "比赛不存在")
		return
	}
	if err != nil {
		helper.Error(c, 1, "读取比赛失败")
		return
	}
	if !canViewDraft(c, d) {
		helper.Error(c, 1, "比赛不存在")
		return
	}
	viewerID, _ := viewerIdentity(c)
	d.IsOwner = viewerID > 0 && viewerID == d.UserID
	msgs, err := ListMessages(id)
	if err != nil {
		helper.Error(c, 1, "读取比赛失败")
		return
	}
	d.Messages = &msgs
	helper.Success(c, api.GetCyberDebateResp(toCyberDebateItem(d)), "ok")
}

// StartCyberDebate 开始一场草稿比赛：POST /cyber-debates/:id/start（需要登录）
func (handler) StartCyberDebate(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		return
	}
	var req api.StartCyberDebateReq
	req.ID = strings.TrimSpace(c.Param("id"))
	id := req.ID
	d, err := GetDebate(id)
	if errors.Is(err, ErrNotFound) {
		helper.Error(c, 1, "比赛不存在")
		return
	}
	if err != nil {
		helper.Error(c, 1, "读取比赛失败")
		return
	}
	if info.UID != d.UserID && info.Role != 1 {
		helper.Error(c, http.StatusForbidden, "无权操作这场比赛")
		return
	}
	if d.Status != model.CyberDebateStatusDraft {
		helper.Error(c, 1, "只有草稿状态的比赛可以开始")
		return
	}
	settings := LoadSettings()
	if !settings.Enabled {
		helper.Error(c, 1, "赛博斗蛐蛐功能暂未开放")
		return
	}
	if moderateDebateInputs(info.UID, d.Motion, d.ProStance, d.ConStance) {
		helper.Error(c, 1, "辩题或立场包含违规内容，无法开赛")
		return
	}
	if settings.RequireRealName {
		user, err := chat.LoadUserState(info.UID)
		if err != nil || user.RealNameStatus != 1 {
			helper.Error(c, http.StatusForbidden, "请先完成实名认证后再开始比赛")
			return
		}
	}
	if err := DefaultService().Start(d); err != nil {
		switch {
		case errors.Is(err, ErrAlreadyRunning):
			helper.Error(c, 1, "比赛已经在进行中")
		case errors.Is(err, ErrUserBusy):
			helper.Error(c, 1, "你已有一场正在进行的辩论，请等待结束或先停止")
		case errors.Is(err, ErrDisabled):
			helper.Error(c, 1, "赛博斗蛐蛐功能暂未开放")
		case errors.Is(err, ErrGlobalBusy):
			helper.Error(c, 1, "当前同时进行的比赛较多，请稍后再试")
		case errors.Is(err, ErrCooldown):
			helper.Error(c, 1, "开赛过于频繁，请稍后再试")
		case errors.Is(err, ErrUserDailyLimit):
			helper.Error(c, 1, "今日开赛次数已达上限，请明天再来")
		case errors.Is(err, ErrGlobalDailyLimit):
			helper.Error(c, 1, "今日全站比赛额度已用完，请明天再来")
		default:
			helper.Error(c, 1, "开始比赛失败")
		}
		return
	}
	helper.Success(c, api.StartCyberDebateResp{ID: d.ID, Status: model.CyberDebateStatusRunning}, "比赛已开始")
}

// StopCyberDebate 停止正在运行的比赛：POST /cyber-debates/:id/stop（需要登录）
func (handler) StopCyberDebate(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		return
	}
	var req api.StopCyberDebateReq
	req.ID = strings.TrimSpace(c.Param("id"))
	id := req.ID
	d, err := GetDebate(id)
	if errors.Is(err, ErrNotFound) {
		helper.Error(c, 1, "比赛不存在")
		return
	}
	if err != nil {
		helper.Error(c, 1, "读取比赛失败")
		return
	}
	if info.UID != d.UserID && info.Role != 1 {
		helper.Error(c, http.StatusForbidden, "无权操作这场比赛")
		return
	}
	if !DefaultService().Stop(id) {
		helper.Error(c, 1, "当前没有正在进行的比赛")
		return
	}
	helper.Success(c, api.StopCyberDebateResp{ID: d.ID, Status: "stopping"}, "正在停止比赛")
}

// DeleteCyberDebate 删除一场比赛及其全部消息：DELETE /cyber-debates/:id（需要登录）
func (handler) DeleteCyberDebate(c *gin.Context) {
	info, ok := auth.Get(c)
	if !ok {
		helper.Error(c, http.StatusUnauthorized, "请先登录")
		return
	}
	var req api.DeleteCyberDebateReq
	req.ID = strings.TrimSpace(c.Param("id"))
	id := req.ID
	d, err := GetDebate(id)
	if errors.Is(err, ErrNotFound) {
		helper.Error(c, 1, "比赛不存在")
		return
	}
	if err != nil {
		helper.Error(c, 1, "读取比赛失败")
		return
	}
	if info.UID != d.UserID && info.Role != 1 {
		helper.Error(c, http.StatusForbidden, "无权操作这场比赛")
		return
	}
	DefaultService().CancelIfRunning(id)
	if err := DeleteDebate(id); err != nil {
		if errors.Is(err, ErrNotFound) {
			helper.Error(c, 1, "比赛不存在")
			return
		}
		helper.Error(c, 1, "删除比赛失败")
		return
	}
	helper.Success(c, api.DeleteCyberDebateResp{}, "已删除")
}

// CyberDebateEvents 是比赛实时事件流（SSE）：GET /cyber-debates/:id/events
func (handler) CyberDebateEvents(c *gin.Context) {
	var req api.CyberDebateEventsReq
	req.ID = strings.TrimSpace(c.Param("id"))
	id := req.ID
	d, err := GetDebate(id)
	if errors.Is(err, ErrNotFound) {
		c.JSON(http.StatusNotFound, api.ErrorResp{Code: 404, Msg: "比赛不存在"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, api.ErrorResp{Code: 500, Msg: "读取比赛失败"})
		return
	}
	if !canViewDraft(c, d) {
		c.JSON(http.StatusNotFound, api.ErrorResp{Code: 404, Msg: "比赛不存在"})
		return
	}
	service := DefaultService()
	ip := c.ClientIP()
	if !service.AcquireSSE(ip, id) {
		c.JSON(http.StatusTooManyRequests, api.ErrorResp{Code: 429, Msg: "观看连接数过多，请稍后再试"})
		return
	}
	defer service.ReleaseSSE(ip, id)

	h := c.Writer.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	c.Writer.WriteHeader(http.StatusOK)

	if !writeSSE(c, StreamEvent{Type: "connected", Data: map[string]string{"id": id}}) {
		return
	}
	if msgs, err := ListMessages(id); err == nil {
		if len(msgs) > 200 {
			msgs = msgs[len(msgs)-200:]
		}
		for _, m := range msgs {
			if !writeSSE(c, StreamEvent{Type: "message", Data: m}) {
				return
			}
		}
	}
	if latest, err := GetDebate(id); err == nil {
		d = latest
	}
	if !writeSSE(c, StreamEvent{
		Type: "status",
		Data: map[string]string{"status": d.Status, "stage": d.Stage},
	}) {
		return
	}
	if d.Result != nil {
		if !writeSSE(c, StreamEvent{Type: "verdict", Data: d.Result}) {
			return
		}
	}

	ch := service.Subscribe(id)
	defer service.Unsubscribe(id, ch)

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-c.Request.Context().Done():
			return
		case evt := <-ch:
			if !writeSSE(c, evt) {
				return
			}
		case <-ticker.C:
			_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(15 * time.Second))
			if _, err := fmt.Fprint(c.Writer, ": keepalive\n\n"); err != nil {
				return
			}
			c.Writer.Flush()
		}
	}
}

func writeSSE(c *gin.Context, evt StreamEvent) bool {
	payload, err := json.Marshal(evt)
	if err != nil {
		return true
	}
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(15 * time.Second))
	if _, err := fmt.Fprintf(c.Writer, "data: %s\n\n", payload); err != nil {
		return false
	}
	c.Writer.Flush()
	return true
}

func viewerIdentity(c *gin.Context) (int64, bool) {
	if info, ok := auth.Get(c); ok {
		return info.UID, info.Role == 1
	}
	return 0, false
}

func canViewDraft(c *gin.Context, d *model.CyberDebate) bool {
	if d.Status != model.CyberDebateStatusDraft {
		return true
	}
	viewerID, isAdmin := viewerIdentity(c)
	return isAdmin || (viewerID > 0 && viewerID == d.UserID)
}

func moderateDebateInputs(userID int64, fields ...string) bool {
	for _, field := range fields {
		if result := chat.ModerateContent(field); result.Blocked {
			chat.RecordModeration(userID, nil, "keyword", "block", "赛博斗蛐蛐辩题或立场命中敏感词："+result.Reason)
			return true
		}
	}
	return false
}

func newCyberDebateID() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

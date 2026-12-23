package chat

import (
	api "blog/api/chat"
	"blog/config"
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	CloseCodeSessionInvalid = 4001
	CloseCodeKicked         = 4003
	CloseCodeBanned         = 1008
)

// Service 组合 Hub、限流器与配置，是聊天室的核心服务对象。
type Service struct {
	hub             *Hub
	limiter         *UserLimiter
	connLimiter     *ConnLimiter
	allowedOrigins  map[string]struct{}
	requireRealName bool
}

var (
	defaultServiceMu sync.RWMutex
	defaultService   *Service
)

// InitService 创建默认聊天室服务并启动 Hub 循环，main 启动时调用一次。
func InitService(cfg config.ChatConfig) *Service {
	service := NewService(cfg)
	go service.hub.run()
	defaultServiceMu.Lock()
	defaultService = service
	defaultServiceMu.Unlock()
	return service
}

// Default 返回全局聊天室服务。
func Default() *Service {
	defaultServiceMu.RLock()
	defer defaultServiceMu.RUnlock()
	return defaultService
}

// Shutdown 优雅关闭 Hub，向所有在线连接发送 Going Away 关闭帧。
func Shutdown(ctx context.Context) {
	if service := Default(); service != nil {
		service.hub.shutdownHub(ctx)
	}
}

func NewService(cfg config.ChatConfig) *Service {
	origins := make(map[string]struct{}, len(cfg.AllowedOrigins))
	for _, origin := range cfg.AllowedOrigins {
		normalized := normalizeOrigin(origin)
		if normalized != "" {
			origins[normalized] = struct{}{}
		}
	}
	settings := LoadSettings()
	maxConns := settings.MaxConnectionsPerIP
	if maxConns <= 0 {
		maxConns = cfg.MaxConnectionsPerIP
	}
	return &Service{
		hub:             NewHub(),
		limiter:         NewUserLimiter(settings.RatePerSecond, settings.RateBurst),
		connLimiter:     NewConnLimiter(maxConns),
		allowedOrigins:  origins,
		requireRealName: settings.RequireRealName || cfg.RequireRealName,
	}
}

func normalizeOrigin(origin string) string {
	return strings.ToLower(strings.TrimRight(strings.TrimSpace(origin), "/"))
}

// OriginAllowed 校验 WebSocket 握手的 Origin；无 Origin 的非浏览器客户端放行。
func (s *Service) OriginAllowed(origin string) bool {
	if strings.TrimSpace(origin) == "" {
		return true
	}
	_, ok := s.allowedOrigins[normalizeOrigin(origin)]
	return ok
}

func (s *Service) AllowConnection(ip string) bool {
	return s.connLimiter.Acquire(ip)
}

func (s *Service) ReleaseConnection(ip string) {
	s.connLimiter.Release(ip)
}

func (s *Service) KickUser(userID int64, code int, reason string) {
	s.hub.KickUser(userID, code, reason)
}

func (s *Service) SendToUser(userID int64, msg []byte) {
	s.hub.SendToUser(userID, msg)
}

func (s *Service) Broadcast(msg []byte) {
	s.hub.Broadcast(msg)
}

// OnlineCount 返回当前在线 WebSocket 连接数。
func (s *Service) OnlineCount() int {
	return s.hub.OnlineCount()
}

// OnlineUsers 返回当前在线用户列表（按用户聚合连接数）。
func (s *Service) OnlineUsers() []api.OnlineUser {
	return s.hub.OnlineUsers()
}

// NotifyMuted 向被禁言的在线用户下发错误提示。
func (s *Service) NotifyMuted(userID int64, minutes int) {
	if minutes < 1 {
		minutes = 1
	}
	s.hub.SendToUser(userID, ErrorEvent(CodeMuted, fmt.Sprintf("你已被禁言，剩余 %d 分钟", minutes)))
}

// Serve 完成升级后的连接接入：查询断线期间遗漏消息作为初始 sync，注册到 Hub 并启动读写循环。
func (s *Service) Serve(conn *websocket.Conn, user *User, ip string, lastID int64) {
	settings := LoadSettings()
	var initial [][]byte
	if lastID > 0 {
		missed, err := QueryMessagesAfter(lastID, settings.MaxSyncMessages)
		if err != nil {
			log.Printf("查询断线补发消息失败 user=%d: %v", user.ID, err)
		} else if len(missed) > 0 {
			initial = append(initial, SyncEvent(missed))
		}
	} else {
		// 新加入或重新进入聊天室的用户没有本地游标，首次连接可配置数量的最近正常消息。
		recent, err := QueryHistory(0, settings.InitialHistoryLimit)
		if err != nil {
			log.Printf("查询初始历史消息失败 user=%d: %v", user.ID, err)
		} else if len(recent) > 0 {
			initial = append(initial, SyncEvent(recent))
		}
	}
	if muted, err := GetGlobalMuted(); err != nil {
		log.Printf("读取全员禁言设置失败: %v", err)
	} else if muted {
		initial = append(initial, GlobalMuteEvent(true))
	}

	client := &Client{
		hub:         s.hub,
		conn:        conn,
		user:        user,
		ip:          ip,
		connectedAt: time.Now(),
		send:        make(chan []byte, settings.SendBufferSize),
		closeCh:     make(chan closeSignal, 1),
		initial:     initial,
		writeDone:   make(chan struct{}),
	}
	s.hub.Register(client)
	go client.writeLoop()
	go client.readLoop(s)
}

// handleClientMessage 按 skill 的链路处理一条消息：校验 → 最新用户状态 → 限流 → 审核 → 落库 → 广播。
// 返回 shouldClose=true 时读循环会发送对应关闭码并断开连接。
func (s *Service) handleClientMessage(c *Client, data []byte) (closeCode int, closeReason string, shouldClose bool) {
	incoming, protoErr := ParseClientMessage(data)
	if protoErr != nil {
		s.hub.SendToClient(c, ErrorEvent(protoErr.Code, protoErr.Message))
		return 0, "", false
	}

	now := time.Now()
	fresh, err := LoadUserState(c.user.ID)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return CloseCodeSessionInvalid, "账号不可用", true
		}
		log.Printf("加载聊天室用户状态失败 user=%d: %v", c.user.ID, err)
		s.hub.SendToClient(c, ErrorEvent(CodeSendFailed, "消息发送失败，请稍后重试"))
		return 0, "", false
	}
	if fresh.Deleted {
		return CloseCodeSessionInvalid, "账号不可用", true
	}
	if fresh.IsBannedAt(now) {
		return CloseCodeBanned, "账号已被封禁", true
	}
	if fresh.TokenVersion != c.user.TokenVersion {
		return CloseCodeSessionInvalid, "登录状态已失效", true
	}
	if fresh.IsMutedAt(now) {
		remaining := fresh.MuteRemainingMinutes(now)
		s.hub.SendToClient(c, ErrorEvent(CodeMuted, fmt.Sprintf("你已被禁言，剩余 %d 分钟", remaining)))
		return 0, "", false
	}
	if fresh.Role != 1 {
		globalMuted, err := GetGlobalMuted()
		if err != nil {
			log.Printf("读取全员禁言设置失败: %v", err)
		} else if globalMuted {
			s.hub.SendToClient(c, ErrorEvent(CodeGlobalMuted, "全员禁言中，暂时无法发言"))
			return 0, "", false
		}
	}
	if s.requireRealName && fresh.RealNameStatus != 1 {
		s.hub.SendToClient(c, ErrorEvent(CodeRealNameNeeded, "请先完成实名认证后再发言"))
		return 0, "", false
	}

	if !s.limiter.Allow(c.user.ID) {
		s.hub.SendToClient(c, ErrorEvent(CodeRateLimited, "发送过于频繁，请稍后再试"))
		return 0, "", false
	}

	var reply *ReplySnapshot
	if incoming.ReplyToID > 0 {
		snap, err := GetReplySnapshot(incoming.ReplyToID)
		if err != nil {
			if errors.Is(err, ErrMessageNotFound) {
				s.hub.SendToClient(c, ErrorEvent(CodeReplyNotFound, "引用的消息不存在或已被撤回，请重新选择"))
				return 0, "", false
			}
			log.Printf("查询引用消息失败 user=%d msg=%d: %v", c.user.ID, incoming.ReplyToID, err)
			s.hub.SendToClient(c, ErrorEvent(CodeSendFailed, "消息发送失败，请稍后重试"))
			return 0, "", false
		}
		reply = snap
	}

	if result := ModerateContent(incoming.Content); result.Blocked {
		RecordModeration(c.user.ID, nil, "keyword", "block", result.Reason)
		s.hub.SendToClient(c, ErrorEvent(CodeSensitive, "消息包含违规内容，请修改后再发送"))
		return 0, "", false
	}

	stored, duplicate, err := SaveMessage(fresh, incoming.ClientMsgID, incoming.Content, "", reply)
	if err != nil {
		log.Printf("消息落库失败 user=%d: %v", c.user.ID, err)
		s.hub.SendToClient(c, ErrorEvent(CodeSendFailed, "消息发送失败，请稍后重试"))
		return 0, "", false
	}
	if duplicate {
		// 同一 client_msg_id 重复发送视为重发，忽略且不再广播。
		return 0, "", false
	}

	s.hub.Broadcast(ChatEvent(stored))
	return 0, "", false
}

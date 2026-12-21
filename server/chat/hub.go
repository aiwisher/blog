package chat

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type closeSignal struct {
	code   int
	reason string
}

type kickCommand struct {
	userID int64
	code   int
	reason string
}

type directClientMsg struct {
	client *Client
	msg    []byte
}

type userMessage struct {
	userID int64
	msg    []byte
}

// OnlineUser 是后台在线用户列表条目（按用户聚合多条连接）。
type OnlineUser struct {
	UserID      int64      `json:"user_id"`
	Username    string     `json:"username"`
	Role        int32      `json:"role"`
	Connections int        `json:"connections"`
	ConnectedAt time.Time  `json:"connected_at"`
	MutedUntil  *time.Time `json:"muted_until"`
}

// Hub 用单个 goroutine 管理连接表，所有 map 读写都发生在 run() 内，
// 网络写、数据库读写、内容审核都在各自的 goroutine 中完成。
type Hub struct {
	clients        map[*Client]bool
	register       chan *Client
	unregister     chan *Client
	broadcast      chan []byte
	directClient   chan directClientMsg
	sendUser       chan userMessage
	kick           chan kickCommand
	onlineReq      chan chan int
	onlineUsersReq chan chan []OnlineUser
	shutdown       chan struct{}
	done           chan struct{}
	shutdownOnce   sync.Once
}

// Client 表示一条 WebSocket 连接：readLoop 负责读与业务处理，writeLoop 独占写操作。
type Client struct {
	hub         *Hub
	conn        *websocket.Conn
	user        *User
	ip          string
	connectedAt time.Time
	send        chan []byte
	closeCh     chan closeSignal
	initial     [][]byte
	writeDone   chan struct{}
	closeOnce   sync.Once
}

func NewHub() *Hub {
	return &Hub{
		clients:        make(map[*Client]bool),
		register:       make(chan *Client, 128),
		unregister:     make(chan *Client, 128),
		broadcast:      make(chan []byte, 512),
		directClient:   make(chan directClientMsg, 256),
		sendUser:       make(chan userMessage, 128),
		kick:           make(chan kickCommand, 32),
		onlineReq:      make(chan chan int, 8),
		onlineUsersReq: make(chan chan []OnlineUser, 8),
		shutdown:       make(chan struct{}),
		done:           make(chan struct{}),
	}
}

func (h *Hub) run() {
	defer close(h.done)
	for {
		select {
		case c := <-h.register:
			h.clients[c] = true
			for _, msg := range c.initial {
				c.enqueue(h, msg)
			}
			h.broadcastLocked(OnlineEvent(h.onlineUserCountLocked()))
			h.broadcastLocked(SystemEvent(c.user.Nickname + " 加入了聊天室"))
		case c := <-h.unregister:
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				close(c.send)
				h.broadcastLocked(OnlineEvent(h.onlineUserCountLocked()))
				h.broadcastLocked(SystemEvent(c.user.Nickname + " 离开了聊天室"))
			}
		case msg := <-h.broadcast:
			h.broadcastLocked(msg)
		case req := <-h.directClient:
			if _, ok := h.clients[req.client]; ok {
				req.client.enqueue(h, req.msg)
			}
		case req := <-h.sendUser:
			for c := range h.clients {
				if c.user.ID == req.userID {
					c.enqueue(h, req.msg)
				}
			}
		case cmd := <-h.kick:
			kicked := false
			for c := range h.clients {
				if c.user.ID == cmd.userID {
					delete(h.clients, c)
					c.signalClose(cmd.code, cmd.reason)
					kicked = true
				}
			}
			if kicked {
				h.broadcastLocked(OnlineEvent(h.onlineUserCountLocked()))
			}
		case reply := <-h.onlineReq:
			select {
			case reply <- h.onlineUserCountLocked():
			default:
			}
		case reply := <-h.onlineUsersReq:
			reply <- h.collectOnlineUsersLocked()
		case <-h.shutdown:
			for c := range h.clients {
				delete(h.clients, c)
				c.signalClose(websocket.CloseGoingAway, "server shutting down")
			}
			return
		}
	}
}

func (h *Hub) broadcastLocked(msg []byte) {
	for c := range h.clients {
		c.enqueue(h, msg)
	}
}

// onlineUserCountLocked 统计在线账号数（按 user_id 去重，同一账号多开只算 1）。
func (h *Hub) onlineUserCountLocked() int {
	users := make(map[int64]struct{}, len(h.clients))
	for c := range h.clients {
		users[c.user.ID] = struct{}{}
	}
	return len(users)
}

func (h *Hub) collectOnlineUsersLocked() []OnlineUser {
	index := make(map[int64]int)
	list := make([]OnlineUser, 0)
	for c := range h.clients {
		if idx, ok := index[c.user.ID]; ok {
			list[idx].Connections++
			if !c.connectedAt.IsZero() && c.connectedAt.Before(list[idx].ConnectedAt) {
				list[idx].ConnectedAt = c.connectedAt
			}
			continue
		}
		index[c.user.ID] = len(list)
		list = append(list, OnlineUser{
			UserID:      c.user.ID,
			Username:    c.user.Nickname,
			Role:        c.user.Role,
			Connections: 1,
			ConnectedAt: c.connectedAt,
		})
	}
	return list
}

// enqueue 只能在 Hub 的 run() goroutine 中调用，避免并发关闭 send channel 导致 panic。
// 发送缓冲已满视为慢客户端，直接移除并关闭连接，防止拖死全场。
func (c *Client) enqueue(h *Hub, msg []byte) {
	select {
	case c.send <- msg:
	default:
		delete(h.clients, c)
		close(c.send)
		_ = c.conn.Close()
	}
}

func (c *Client) signalClose(code int, reason string) {
	c.closeOnce.Do(func() {
		select {
		case c.closeCh <- closeSignal{code: code, reason: reason}:
		default:
		}
	})
}

func (h *Hub) Register(c *Client) {
	select {
	case h.register <- c:
	case <-h.done:
		c.signalClose(websocket.CloseGoingAway, "server shutting down")
	}
}

func (h *Hub) Unregister(c *Client) {
	select {
	case h.unregister <- c:
	case <-h.done:
	}
}

func (h *Hub) Broadcast(msg []byte) {
	if len(msg) == 0 {
		return
	}
	select {
	case h.broadcast <- msg:
	case <-h.done:
	}
}

func (h *Hub) SendToClient(c *Client, msg []byte) {
	if len(msg) == 0 {
		return
	}
	select {
	case h.directClient <- directClientMsg{client: c, msg: msg}:
	case <-h.done:
	}
}

func (h *Hub) SendToUser(userID int64, msg []byte) {
	if len(msg) == 0 || userID <= 0 {
		return
	}
	select {
	case h.sendUser <- userMessage{userID: userID, msg: msg}:
	case <-h.done:
	}
}

func (h *Hub) KickUser(userID int64, code int, reason string) {
	if userID <= 0 {
		return
	}
	select {
	case h.kick <- kickCommand{userID: userID, code: code, reason: reason}:
	case <-h.done:
	}
}

// OnlineCount 通过 Hub 循环读取在线连接数，避免在 Hub 外部直接访问 clients map。
func (h *Hub) OnlineCount() int {
	reply := make(chan int, 1)
	select {
	case h.onlineReq <- reply:
	case <-h.done:
		return 0
	}
	select {
	case count := <-reply:
		return count
	case <-h.done:
		return 0
	case <-time.After(time.Second):
		return 0
	}
}

// OnlineUsers 通过 Hub 循环读取当前在线用户（按用户聚合连接数）。
func (h *Hub) OnlineUsers() []OnlineUser {
	reply := make(chan []OnlineUser, 1)
	select {
	case h.onlineUsersReq <- reply:
	case <-h.done:
		return []OnlineUser{}
	}
	select {
	case list := <-reply:
		return list
	case <-h.done:
		return []OnlineUser{}
	case <-time.After(time.Second):
		return []OnlineUser{}
	}
}

func (h *Hub) shutdownHub(ctx context.Context) {
	h.shutdownOnce.Do(func() {
		close(h.shutdown)
	})
	select {
	case <-h.done:
	case <-ctx.Done():
	}
}

func (c *Client) writeLoop() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("chat writeLoop panic: %v", r)
		}
		close(c.writeDone)
		_ = c.conn.Close()
	}()

	ticker := time.NewTicker(PingPeriod)
	defer ticker.Stop()

	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(WriteWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case sig := <-c.closeCh:
			_ = c.conn.SetWriteDeadline(time.Now().Add(WriteWait))
			reason := truncateRunes(sig.reason, 120)
			_ = c.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(sig.code, reason))
			return
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(WriteWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (c *Client) readLoop(s *Service) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("chat readLoop panic: %v", r)
		}
		c.hub.Unregister(c)
		s.ReleaseConnection(c.ip)
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(MaxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(PongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(PongWait))
	})

	for {
		msgType, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		if msgType != websocket.TextMessage {
			c.hub.SendToClient(c, ErrorEvent(CodeBadType, "仅支持文本消息"))
			continue
		}
		if code, reason, shouldClose := s.handleClientMessage(c, data); shouldClose {
			c.signalClose(code, reason)
			// 等待写循环把 Close 帧发出去再关闭底层连接。
			select {
			case <-c.writeDone:
			case <-time.After(500 * time.Millisecond):
			}
			return
		}
	}
}

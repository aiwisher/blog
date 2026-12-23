package chat

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxContentRunes     = 500
	MaxClientMsgIDLen   = 64
	MaxMessageSize      = 2048
	WriteWait           = 10 * time.Second
	PongWait            = 60 * time.Second
	PingPeriod          = 30 * time.Second
	SendBufferSize      = 64
	MaxSyncMessages     = 100
	MaxHistoryLimit     = 100
	InitialHistoryLimit = 50
	RecallWindow        = 2 * time.Minute
)

const (
	CodeBadJSON         = "BAD_JSON"
	CodeBadType         = "BAD_TYPE"
	CodeEmptyContent    = "EMPTY_CONTENT"
	CodeTooLong         = "TOO_LONG"
	CodeBadClientID     = "BAD_CLIENT_ID"
	CodeBadReply        = "BAD_REPLY"
	CodeReplyNotFound   = "REPLY_NOT_FOUND"
	CodeMuted           = "MUTED"
	CodeBanned          = "BANNED"
	CodeRateLimited     = "RATE_LIMITED"
	CodeSensitive       = "SENSITIVE"
	CodeGlobalMuted     = "GLOBAL_MUTED"
	CodeRealNameNeeded  = "REALNAME_REQUIRED"
	CodeSendFailed      = "SEND_FAILED"
	CodeUnauthenticated = "UNAUTHENTICATED"
)

// ProtocolError 表示客户端报文校验失败，Code 会原样返回给客户端。
type ProtocolError struct {
	Code    string
	Message string
}

func (e *ProtocolError) Error() string {
	return e.Message
}

// IncomingMessage 是客户端发来的 chat 报文（字段白名单）。
type IncomingMessage struct {
	Type        string `json:"type"`
	ClientMsgID string `json:"client_msg_id"`
	Content     string `json:"content"`
	ReplyToID   int64  `json:"reply_to_id"`
}

// ChatPayload 是广播给客户端的聊天消息。
type ChatPayload struct {
	Type            string `json:"type"`
	ID              int64  `json:"id"`
	UserID          int64  `json:"user_id"`
	Username        string `json:"username"`
	Avatar          string `json:"avatar,omitempty"`
	Content         string `json:"content"`
	ReplyToID       int64  `json:"reply_to_id,omitempty"`
	ReplyToUsername string `json:"reply_to_username,omitempty"`
	ReplyToContent  string `json:"reply_to_content,omitempty"`
	IPRegion        string `json:"ip_region,omitempty"`
	CreatedAt       string `json:"created_at"`
}

type SyncPayload struct {
	Type     string        `json:"type"`
	Messages []ChatPayload `json:"messages"`
}

type SystemPayload struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

type OnlinePayload struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

type DeletePayload struct {
	Type string `json:"type"`
	ID   int64  `json:"id"`
}

type RecallPayload struct {
	Type     string `json:"type"`
	ID       int64  `json:"id"`
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
}

type ErrorPayload struct {
	Type    string `json:"type"`
	Code    string `json:"code"`
	Content string `json:"content"`
}

type GlobalMutePayload struct {
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

type UnmutedPayload struct {
	Type string `json:"type"`
}

// ParseClientMessage 解析并校验客户端报文：仅接受 type=chat，长度上限从 config 表 chat 分组读取。
func ParseClientMessage(data []byte) (IncomingMessage, *ProtocolError) {
	settings := LoadSettings()
	var raw IncomingMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return IncomingMessage{}, &ProtocolError{Code: CodeBadJSON, Message: "消息格式不正确"}
	}
	if raw.Type != "chat" {
		return IncomingMessage{}, &ProtocolError{Code: CodeBadType, Message: "仅支持 chat 类型消息"}
	}

	content := strings.TrimSpace(raw.Content)
	length := utf8.RuneCountInString(content)
	if length == 0 {
		return IncomingMessage{}, &ProtocolError{Code: CodeEmptyContent, Message: "消息不能为空"}
	}
	if length > settings.MaxContentRunes {
		return IncomingMessage{}, &ProtocolError{
			Code:    CodeTooLong,
			Message: fmt.Sprintf("消息不能超过 %d 字", settings.MaxContentRunes),
		}
	}

	clientMsgID := strings.TrimSpace(raw.ClientMsgID)
	if !validClientMsgID(clientMsgID, settings.MaxClientMsgIDLen) {
		return IncomingMessage{}, &ProtocolError{Code: CodeBadClientID, Message: "客户端消息ID不合法"}
	}
	if raw.ReplyToID < 0 {
		return IncomingMessage{}, &ProtocolError{Code: CodeBadReply, Message: "引用的消息参数不合法"}
	}

	return IncomingMessage{
		Type:        raw.Type,
		ClientMsgID: clientMsgID,
		Content:     content,
		ReplyToID:   raw.ReplyToID,
	}, nil
}

func validClientMsgID(value string, maxLen int) bool {
	if value == "" {
		return true
	}
	if utf8.RuneCountInString(value) > maxLen {
		return false
	}
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-' || r == '_' || r == '.' || r == ':':
		default:
			return false
		}
	}
	return true
}

func mustJSON(v any) []byte {
	data, err := json.Marshal(v)
	if err != nil {
		return []byte(`{"type":"error","code":"INTERNAL","content":"系统内部错误"}`)
	}
	return data
}

func ErrorEvent(code, content string) []byte {
	return mustJSON(ErrorPayload{Type: "error", Code: code, Content: content})
}

func chatPayloadOf(msg StoredMessage) ChatPayload {
	return ChatPayload{
		Type:            "chat",
		ID:              msg.ID,
		UserID:          msg.UserID,
		Username:        msg.Username,
		Avatar:          msg.Avatar,
		Content:         msg.Content,
		ReplyToID:       msg.ReplyToID,
		ReplyToUsername: msg.ReplyToUsername,
		ReplyToContent:  msg.ReplyToContent,
		IPRegion:        msg.IPRegion,
		CreatedAt:       msg.CreatedAt.Format(time.RFC3339),
	}
}

func ChatEvent(msg StoredMessage) []byte {
	return mustJSON(chatPayloadOf(msg))
}

func SyncEvent(messages []StoredMessage) []byte {
	items := make([]ChatPayload, 0, len(messages))
	for _, msg := range messages {
		items = append(items, chatPayloadOf(msg))
	}
	return mustJSON(SyncPayload{Type: "sync", Messages: items})
}

func SystemEvent(content string) []byte {
	return mustJSON(SystemPayload{Type: "system", Content: content})
}

func OnlineEvent(count int) []byte {
	return mustJSON(OnlinePayload{Type: "online", Count: count})
}

func DeleteEvent(id int64) []byte {
	return mustJSON(DeletePayload{Type: "delete", ID: id})
}

func RecallEvent(id, userID int64, username string) []byte {
	return mustJSON(RecallPayload{Type: "recall", ID: id, UserID: userID, Username: username})
}

func GlobalMuteEvent(enabled bool) []byte {
	return mustJSON(GlobalMutePayload{Type: "mute_all", Enabled: enabled})
}

func UnmutedEvent() []byte {
	return mustJSON(UnmutedPayload{Type: "unmuted"})
}

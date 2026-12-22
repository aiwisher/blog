package cyberdebate

import "sync"

// StreamEvent 是推送给前端 SSE 连接的事件信封。
type StreamEvent struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

// Hub 按比赛 ID 维护 SSE 订阅者，向一场比赛的所有观看者广播事件。
type Hub struct {
	mu   sync.Mutex
	subs map[string]map[chan StreamEvent]struct{}
}

func NewHub() *Hub {
	return &Hub{subs: make(map[string]map[chan StreamEvent]struct{})}
}

func (h *Hub) Subscribe(debateID string) chan StreamEvent {
	ch := make(chan StreamEvent, 4096)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[debateID] == nil {
		h.subs[debateID] = make(map[chan StreamEvent]struct{})
	}
	h.subs[debateID][ch] = struct{}{}
	return ch
}

func (h *Hub) Unsubscribe(debateID string, ch chan StreamEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.subs[debateID]; ok {
		delete(set, ch)
		if len(set) == 0 {
			delete(h.subs, debateID)
		}
	}
}

// Publish 非阻塞广播，单个观看者消费过慢时丢弃事件而不卡住比赛流程。
func (h *Hub) Publish(debateID string, evt StreamEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs[debateID] {
		select {
		case ch <- evt:
		default:
		}
	}
}

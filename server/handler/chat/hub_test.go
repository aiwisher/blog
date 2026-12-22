package chat

import (
	"blog/config"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func readEvent(t *testing.T, conn *websocket.Conn, timeout time.Duration) (string, map[string]any) {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(timeout))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read message: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatalf("unmarshal %q: %v", string(data), err)
	}
	eventType, _ := payload["type"].(string)
	return eventType, payload
}

func TestHubBroadcastAndKick(t *testing.T) {
	service := NewService(config.ChatConfig{MaxConnectionsPerIP: 10})
	go service.hub.run()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		service.hub.shutdownHub(ctx)
	}()

	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		nickname := "alice"
		if r.URL.Query().Get("user") == "bob" {
			nickname = "bob"
		}
		service.Serve(conn, &User{ID: int64(len(nickname)), Nickname: nickname}, "127.0.0.1", 0)
	}))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	dial := func(user string) *websocket.Conn {
		conn, _, err := websocket.DefaultDialer.Dial(wsURL+"?user="+user, nil)
		if err != nil {
			t.Fatalf("dial %s: %v", user, err)
		}
		return conn
	}

	alice := dial("alice")
	defer alice.Close()

	gotOnline1 := false
	for i := 0; i < 3; i++ {
		eventType, payload := readEvent(t, alice, 2*time.Second)
		if eventType == "online" && payload["count"] == float64(1) {
			gotOnline1 = true
			break
		}
	}
	if !gotOnline1 {
		t.Fatal("alice did not receive online count 1")
	}

	bob := dial("bob")
	defer bob.Close()

	gotOnline2 := false
	gotJoin := false
	for i := 0; i < 6; i++ {
		eventType, payload := readEvent(t, alice, 2*time.Second)
		if eventType == "online" && payload["count"] == float64(2) {
			gotOnline2 = true
		}
		if eventType == "system" {
			if content, _ := payload["content"].(string); strings.Contains(content, "bob") {
				gotJoin = true
			}
		}
		if gotOnline2 && gotJoin {
			break
		}
	}
	if !gotOnline2 || !gotJoin {
		t.Fatalf("alice expected online=2 and bob join system message, got online2=%v join=%v", gotOnline2, gotJoin)
	}

	service.KickUser(3, CloseCodeKicked, "kick test")
	_ = bob.SetReadDeadline(time.Now().Add(2 * time.Second))
	closed := false
	for i := 0; i < 4; i++ {
		if _, _, err := bob.ReadMessage(); err != nil {
			if websocket.IsCloseError(err, CloseCodeKicked) {
				closed = true
			}
			break
		}
	}
	if !closed {
		t.Fatal("bob should be closed with kick code 4003")
	}
}

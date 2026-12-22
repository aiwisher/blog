package chat

import (
	"strings"
	"testing"
)

func TestParseClientMessageReply(t *testing.T) {
	msg, err := ParseClientMessage([]byte(`{"type":"chat","content":"回复","reply_to_id":42}`))
	if err != nil {
		t.Fatalf("unexpected error: %+v", err)
	}
	if msg.ReplyToID != 42 {
		t.Fatalf("reply_to_id = %d, want 42", msg.ReplyToID)
	}
	if _, err := ParseClientMessage([]byte(`{"type":"chat","content":"回复","reply_to_id":-1}`)); err == nil || err.Code != CodeBadReply {
		t.Fatalf("want code %s, got %+v", CodeBadReply, err)
	}
}

func TestParseClientMessage(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantCode string
		wantText string
	}{
		{name: "valid", input: `{"type":"chat","client_msg_id":"uuid-1","content":" 你好 "}`, wantText: "你好"},
		{name: "invalid json", input: `{bad`, wantCode: CodeBadJSON},
		{name: "unknown type", input: `{"type":"ping","content":"hi"}`, wantCode: CodeBadType},
		{name: "empty content", input: `{"type":"chat","content":"   "}`, wantCode: CodeEmptyContent},
		{name: "too long", input: `{"type":"chat","content":"` + strings.Repeat("字", MaxContentRunes+1) + `"}`, wantCode: CodeTooLong},
		{name: "bad client id", input: `{"type":"chat","client_msg_id":"bad id!","content":"hi"}`, wantCode: CodeBadClientID},
		{name: "long client id", input: `{"type":"chat","client_msg_id":"` + strings.Repeat("a", MaxClientMsgIDLen+1) + `","content":"hi"}`, wantCode: CodeBadClientID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, err := ParseClientMessage([]byte(tt.input))
			if tt.wantCode != "" {
				if err == nil || err.Code != tt.wantCode {
					t.Fatalf("want code %s, got %+v", tt.wantCode, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %+v", err)
			}
			if msg.Content != tt.wantText {
				t.Fatalf("want content %q, got %q", tt.wantText, msg.Content)
			}
		})
	}
}

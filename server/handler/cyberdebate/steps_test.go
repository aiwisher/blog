package cyberdebate

import (
	"strings"
	"testing"

	"blog/dao/model"
)

func TestParseVerdict(t *testing.T) {
	raw := "```json\n{\"winner\":\"反方\",\"pro_score\":78,\"con_score\":84,\"best_debater\":\"反方二辩\",\"reason\":\"理由\",\"summary\":\"总结\"}\n```"
	v := parseVerdict(raw)
	if v.Winner != "反方" || v.ProScore != 78 || v.ConScore != 84 || v.BestDebater != "反方二辩" {
		t.Fatalf("unexpected verdict: %+v", v)
	}

	fallback := parseVerdict("not json at all")
	if fallback.Winner != "平局" || fallback.ProScore != 0 || fallback.ConScore != 0 || fallback.Reason != "not json at all" {
		t.Fatalf("unexpected fallback: %+v", fallback)
	}

	normalized := parseVerdict(`{"winner":"红方","pro_score":120,"con_score":-1}`)
	if normalized.Winner != "平局" || normalized.ProScore != 0 || normalized.ConScore != 0 {
		t.Fatalf("expected normalized verdict, got %+v", normalized)
	}
}

func TestCleanSpeech(t *testing.T) {
	if got := cleanSpeech("  正方一辩： 各位好  "); got != "各位好" {
		t.Fatalf("unexpected clean speech: %q", got)
	}
	if got := cleanSpeech("没有前缀的发言"); got != "没有前缀的发言" {
		t.Fatalf("unexpected clean speech without prefix: %q", got)
	}
}

func TestBuildTranscript(t *testing.T) {
	history := []model.CyberDebateMessage{
		{Role: "host", Side: "neutral", Speaker: "主持人", Content: "开场白"},
		{Role: "debater", Side: "pro", Speaker: "一辩", Content: "正方立论"},
		{Role: "debater", Side: "con", Speaker: "一辩", Content: "反方立论"},
	}
	got := buildTranscript(history)
	want := "【正方一辩】正方立论\n\n【反方一辩】反方立论"
	if got != want {
		t.Fatalf("unexpected transcript: %q", got)
	}
	if strings.Contains(got, "开场白") {
		t.Fatal("host message should be excluded from transcript")
	}

	long := strings.Repeat("辩", MaxTranscriptRunes+10)
	truncated := buildTranscript([]model.CyberDebateMessage{{Role: "debater", Side: "pro", Speaker: "一辩", Content: long}})
	if !strings.HasPrefix(truncated, "……前文略……") {
		t.Fatal("expected truncation prefix for long transcript")
	}
}

func TestBuildSteps(t *testing.T) {
	quick := buildSteps(model.CyberDebateFormatQuick)
	if len(quick) != 8 || quick[len(quick)-1].Kind != "verdict" {
		t.Fatalf("unexpected quick steps: %d", len(quick))
	}
	standard := buildSteps(model.CyberDebateFormatStandard)
	if len(standard) != 16 || standard[len(standard)-1].Kind != "verdict" {
		t.Fatalf("unexpected standard steps: %d", len(standard))
	}
	closing := standard[len(standard)-4]
	if closing.Side != "con" || closing.Speaker != "四辩" {
		t.Fatalf("standard closing should start with con 4th debater, got %+v", closing)
	}
}

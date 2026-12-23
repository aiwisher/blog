package cyberdebate

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"blog/dao/model"
	"blog/helper"
)

type Runner struct {
	hub            *Hub
	debateSettings Settings
	client         *helper.DeepSeekClient
}

func newRunner(hub *Hub) *Runner {
	debateSettings := LoadSettings()
	cfg := helper.LoadDeepSeekConfig()
	timeout := time.Duration(debateSettings.StreamTimeoutSeconds) * time.Second
	return &Runner{
		hub:            hub,
		debateSettings: debateSettings,
		client:         newDeepSeekClient(cfg, timeout),
	}
}

func (r *Runner) emit(debateID, typ string, data any) {
	r.hub.Publish(debateID, StreamEvent{Type: typ, Data: data})
}

// Run 推进一整场比赛，直到完成、失败或被取消。
func (r *Runner) Run(ctx context.Context, d *model.CyberDebate) {
	if err := SetRunning(d.ID); err != nil {
		log.Printf("更新比赛为 running 失败 debate=%s: %v", d.ID, err)
		r.emit(d.ID, "error", map[string]any{"message": "更新比赛状态失败"})
		r.emit(d.ID, "status", map[string]any{"status": model.CyberDebateStatusFailed, "stage": "比赛中断"})
		return
	}
	r.emit(d.ID, "status", map[string]any{"status": model.CyberDebateStatusRunning, "stage": "准备开场"})

	var history []model.CyberDebateMessage
	for _, st := range buildStepsWithSettings(d.Format, r.debateSettings) {
		if ctx.Err() != nil {
			r.stop(d.ID)
			return
		}
		switch st.Kind {
		case "host":
			msg := &model.CyberDebateMessage{
				DebateID:  d.ID,
				Role:      "host",
				Side:      "neutral",
				Speaker:   "主持人",
				Content:   strings.ReplaceAll(st.HostText, "{motion}", d.Motion),
				Stage:     st.Name,
				CreatedAt: time.Now(),
			}
			if err := InsertMessage(msg); err != nil {
				log.Printf("保存主持人消息失败 debate=%s: %v", d.ID, err)
				r.fail(d.ID, "保存比赛记录失败，请稍后重试")
				return
			}
			r.emit(d.ID, "message", msg)
		case "speech":
			if !r.runSpeech(ctx, d, st, &history) {
				return
			}
		case "verdict":
			if !r.runVerdict(ctx, d, &history) {
				return
			}
		}
	}
}

func (r *Runner) runSpeech(ctx context.Context, d *model.CyberDebate, st step, history *[]model.CyberDebateMessage) bool {
	if err := SetStage(d.ID, st.Stage); err != nil {
		log.Printf("更新比赛阶段失败 debate=%s: %v", d.ID, err)
		r.fail(d.ID, "更新比赛阶段失败，请稍后重试")
		return false
	}
	r.emit(d.ID, "status", map[string]any{"status": model.CyberDebateStatusRunning, "stage": st.Stage})

	tempID := fmt.Sprintf("temp-%d", time.Now().UnixNano())
	r.emit(d.ID, "message_start", map[string]any{
		"id":      tempID,
		"role":    "debater",
		"side":    st.Side,
		"speaker": st.Speaker,
		"stage":   st.Stage,
		"content": "",
	})

	transcript := buildTranscriptWithLimit(*history, r.debateSettings.MaxTranscriptRunes)
	content, err := generateStream(ctx, r.client, []chatMessage{
		{Role: "system", Content: debaterSystemPrompt(d, st, r.debateSettings)},
		{Role: "user", Content: debaterUserPrompt(st, transcript)},
	}, r.debateSettings.TemperatureDebater, r.debateSettings.MaxTokens, func(delta string) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		r.emit(d.ID, "message_delta", map[string]any{"id": tempID, "content": delta})
		return nil
	})
	if err != nil {
		if ctx.Err() != nil {
			r.stop(d.ID)
			return false
		}
		r.emit(d.ID, "message_end", map[string]any{"id": tempID})
		log.Printf("AI 生成发言失败 debate=%s stage=%s: %v", d.ID, st.Stage, err)
		r.fail(d.ID, "AI 生成发言失败，请稍后重试")
		return false
	}

	cleaned := truncateRunes(cleanSpeech(content), 4000)
	if cleaned == "" {
		r.fail(d.ID, "AI 生成发言失败：返回内容为空")
		return false
	}
	r.emit(d.ID, "message_end", map[string]any{"id": tempID})

	msg := &model.CyberDebateMessage{
		DebateID:  d.ID,
		Role:      "debater",
		Side:      st.Side,
		Speaker:   st.Speaker,
		Content:   cleaned,
		Stage:     st.Stage,
		CreatedAt: time.Now(),
	}
	if err := InsertMessage(msg); err != nil {
		log.Printf("保存发言失败 debate=%s: %v", d.ID, err)
		r.fail(d.ID, "保存发言失败，请稍后重试")
		return false
	}
	*history = append(*history, *msg)
	r.emit(d.ID, "message", msg)
	return true
}

func (r *Runner) runVerdict(ctx context.Context, d *model.CyberDebate, history *[]model.CyberDebateMessage) bool {
	if err := SetStage(d.ID, "评委点评"); err != nil {
		log.Printf("更新评委阶段失败 debate=%s: %v", d.ID, err)
		r.fail(d.ID, "更新比赛阶段失败，请稍后重试")
		return false
	}
	r.emit(d.ID, "status", map[string]any{"status": model.CyberDebateStatusRunning, "stage": "评委点评"})

	judgePrompt := strings.TrimSpace(r.debateSettings.JudgePrompt)
	if judgePrompt == "" {
		judgePrompt = judgeSystemPrompt
	}
	raw, err := generateStream(ctx, r.client, []chatMessage{
		{Role: "system", Content: judgePrompt},
		{Role: "user", Content: judgeUserPrompt(d, buildTranscriptWithLimit(*history, r.debateSettings.MaxTranscriptRunes))},
	}, r.debateSettings.TemperatureJudge, r.debateSettings.MaxTokens, nil)
	if err != nil {
		if ctx.Err() != nil {
			r.stop(d.ID)
			return false
		}
		log.Printf("AI 生成评委点评失败 debate=%s: %v", d.ID, err)
		r.fail(d.ID, "AI 生成评委点评失败，请稍后重试")
		return false
	}

	verdict := parseVerdict(raw)
	msg := &model.CyberDebateMessage{
		DebateID:  d.ID,
		Role:      "judge",
		Side:      "neutral",
		Speaker:   "评委",
		Content:   formatVerdict(verdict),
		Stage:     "评委点评",
		CreatedAt: time.Now(),
	}
	if err := InsertMessage(msg); err != nil {
		log.Printf("保存评委点评失败 debate=%s: %v", d.ID, err)
		r.fail(d.ID, "保存评委点评失败，请稍后重试")
		return false
	}
	r.emit(d.ID, "message", msg)

	resultJSON, err := EncodeResult(verdict)
	if err != nil {
		log.Printf("编码评委结果失败 debate=%s: %v", d.ID, err)
		r.fail(d.ID, "保存比赛结果失败，请稍后重试")
		return false
	}
	if err := SetFinished(d.ID, model.CyberDebateStatusCompleted, "比赛结束", resultJSON); err != nil {
		log.Printf("更新比赛结果失败 debate=%s: %v", d.ID, err)
		r.fail(d.ID, "更新比赛状态失败，请稍后重试")
		return false
	}

	r.emit(d.ID, "verdict", verdict)
	r.emit(d.ID, "status", map[string]any{"status": model.CyberDebateStatusCompleted, "stage": "比赛结束"})
	return true
}

func (r *Runner) fail(debateID, message string) {
	_ = SetFinished(debateID, model.CyberDebateStatusFailed, "比赛中断", "")
	r.emit(debateID, "error", map[string]any{"message": message})
	r.emit(debateID, "status", map[string]any{"status": model.CyberDebateStatusFailed, "stage": "比赛中断"})
}

func (r *Runner) stop(debateID string) {
	_ = SetFinished(debateID, model.CyberDebateStatusStopped, "比赛已停止", "")
	r.emit(debateID, "status", map[string]any{"status": model.CyberDebateStatusStopped, "stage": "比赛已停止"})
}

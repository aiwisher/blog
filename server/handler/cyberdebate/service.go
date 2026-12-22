package cyberdebate

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"blog/dao/model"
)

const (
	SSEMaxConnPerIP            = 5
	SSEMaxSubscribersPerDebate = 100
	DebateTimeout              = 10 * time.Minute
)

var (
	ErrAlreadyRunning   = errors.New("debate is already running")
	ErrUserBusy         = errors.New("user already has a running debate")
	ErrDisabled         = errors.New("cyber debate is disabled")
	ErrGlobalBusy       = errors.New("global concurrent limit reached")
	ErrCooldown         = errors.New("start cooldown active")
	ErrUserDailyLimit   = errors.New("user daily limit reached")
	ErrGlobalDailyLimit = errors.New("global daily limit reached")
)

type runEntry struct {
	cancel context.CancelFunc
	userID int64
}

// Service 管理所有正在运行的比赛及其取消函数，并持有 SSE Hub。
type Service struct {
	hub       *Hub
	mu        sync.Mutex
	runs      map[string]*runEntry
	sseIP     *ConnLimiter
	sseDebate *ConnLimiter
}

func NewService() *Service {
	return &Service{
		hub:       NewHub(),
		runs:      make(map[string]*runEntry),
		sseIP:     NewConnLimiter(SSEMaxConnPerIP),
		sseDebate: NewConnLimiter(SSEMaxSubscribersPerDebate),
	}
}

var defaultService = NewService()

func DefaultService() *Service {
	return defaultService
}

func (s *Service) Subscribe(debateID string) chan StreamEvent {
	return s.hub.Subscribe(debateID)
}

func (s *Service) Unsubscribe(debateID string, ch chan StreamEvent) {
	s.hub.Unsubscribe(debateID, ch)
}

// AcquireSSE 占用一个 SSE 观看名额，同时限制单 IP 并发连接数与单场比赛订阅人数。
func (s *Service) AcquireSSE(ip, debateID string) bool {
	if !s.sseIP.Acquire(ip) {
		return false
	}
	if !s.sseDebate.Acquire(debateID) {
		s.sseIP.Release(ip)
		return false
	}
	return true
}

func (s *Service) ReleaseSSE(ip, debateID string) {
	s.sseDebate.Release(debateID)
	s.sseIP.Release(ip)
}

// Start 同步把比赛置为 running 并启动后台执行，避免前端打开页面时仍读到 draft 状态。
// 开赛前在锁内统一校验功能开关、并发上限、冷却时间与每日配额。
func (s *Service) Start(d *model.CyberDebate) error {
	settings := LoadSettings()
	if !settings.Enabled {
		return ErrDisabled
	}
	s.mu.Lock()
	if _, ok := s.runs[d.ID]; ok {
		s.mu.Unlock()
		return ErrAlreadyRunning
	}
	for _, entry := range s.runs {
		if entry.userID == d.UserID {
			s.mu.Unlock()
			return ErrUserBusy
		}
	}
	if len(s.runs) >= settings.MaxConcurrent {
		s.mu.Unlock()
		return ErrGlobalBusy
	}
	now := time.Now()
	if settings.CooldownSeconds > 0 {
		last, err := LastStartedAt(d.UserID)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		if !last.IsZero() && now.Sub(last) < time.Duration(settings.CooldownSeconds)*time.Second {
			s.mu.Unlock()
			return ErrCooldown
		}
	}
	since := now.Add(-24 * time.Hour)
	if settings.DailyPerUser > 0 {
		count, err := CountStartedSince(d.UserID, since)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		if count >= int64(settings.DailyPerUser) {
			s.mu.Unlock()
			return ErrUserDailyLimit
		}
	}
	if settings.DailyGlobal > 0 {
		count, err := CountStartedSince(0, since)
		if err != nil {
			s.mu.Unlock()
			return err
		}
		if count >= int64(settings.DailyGlobal) {
			s.mu.Unlock()
			return ErrGlobalDailyLimit
		}
	}
	if err := SetRunning(d.ID); err != nil {
		s.mu.Unlock()
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), DebateTimeout)
	s.runs[d.ID] = &runEntry{cancel: cancel, userID: d.UserID}
	s.mu.Unlock()

	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("赛博斗蛐蛐运行异常: %v", rec)
				_ = SetFinished(d.ID, model.CyberDebateStatusFailed, "比赛中断", "")
				s.hub.Publish(d.ID, StreamEvent{Type: "error", Data: map[string]any{"message": "比赛运行异常，请重试"}})
				s.hub.Publish(d.ID, StreamEvent{Type: "status", Data: map[string]any{"status": model.CyberDebateStatusFailed, "stage": "比赛中断"}})
			}
			s.mu.Lock()
			delete(s.runs, d.ID)
			s.mu.Unlock()
			cancel()
		}()
		newRunner(s.hub).Run(ctx, d)
	}()
	return nil
}

func (s *Service) Stop(debateID string) bool {
	s.mu.Lock()
	entry, ok := s.runs[debateID]
	s.mu.Unlock()
	if !ok {
		return false
	}
	entry.cancel()
	return true
}

func (s *Service) CancelIfRunning(debateID string) {
	s.mu.Lock()
	entry, ok := s.runs[debateID]
	if ok {
		delete(s.runs, debateID)
	}
	s.mu.Unlock()
	if ok {
		entry.cancel()
	}
}

func (s *Service) IsRunning(debateID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.runs[debateID]
	return ok
}

// StopAll 取消所有正在运行的比赛（后台关闭功能或切换 Mock 时调用）。
func (s *Service) StopAll() {
	s.mu.Lock()
	entries := make([]*runEntry, 0, len(s.runs))
	for _, entry := range s.runs {
		entries = append(entries, entry)
	}
	s.mu.Unlock()
	for _, entry := range entries {
		entry.cancel()
	}
}

func (s *Service) Shutdown() {
	s.mu.Lock()
	entries := make([]*runEntry, 0, len(s.runs))
	for _, entry := range s.runs {
		entries = append(entries, entry)
	}
	s.runs = make(map[string]*runEntry)
	s.mu.Unlock()
	for _, entry := range entries {
		entry.cancel()
	}
}

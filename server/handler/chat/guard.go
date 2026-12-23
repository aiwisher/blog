package chat

import (
	"strings"
	"sync"
	"time"
)

type guardEntry struct {
	count   int
	resetAt time.Time
}

type attemptGuard struct {
	mu      sync.Mutex
	entries map[string]*guardEntry
	limit   int
	window  time.Duration
}

func newAttemptGuard(limit int, window time.Duration) *attemptGuard {
	return &attemptGuard{
		entries: make(map[string]*guardEntry),
		limit:   limit,
		window:  window,
	}
}

// consume 在下一次计数前检查是否超限；未超限则计数 +1 并返回 true。
func (g *attemptGuard) consume(key string) bool {
	now := time.Now()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.entries) > 10000 {
		for k, entry := range g.entries {
			if now.After(entry.resetAt) {
				delete(g.entries, k)
			}
		}
	}
	entry, ok := g.entries[key]
	if !ok || now.After(entry.resetAt) {
		g.entries[key] = &guardEntry{count: 1, resetAt: now.Add(g.window)}
		return true
	}
	if entry.count >= g.limit {
		return false
	}
	entry.count++
	return true
}

// blocked 检查是否已达上限（不增加计数）。
func (g *attemptGuard) blocked(key string) bool {
	now := time.Now()
	g.mu.Lock()
	defer g.mu.Unlock()
	entry, ok := g.entries[key]
	if !ok {
		return false
	}
	if now.After(entry.resetAt) {
		delete(g.entries, key)
		return false
	}
	return entry.count >= g.limit
}

func (g *attemptGuard) recordFailure(key string) {
	now := time.Now()
	g.mu.Lock()
	defer g.mu.Unlock()
	entry, ok := g.entries[key]
	if !ok || now.After(entry.resetAt) {
		g.entries[key] = &guardEntry{count: 1, resetAt: now.Add(g.window)}
		return
	}
	if entry.count < 1000 {
		entry.count++
	}
}

func (g *attemptGuard) reset(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.entries, key)
}

func refreshAttemptGuard(g *attemptGuard, limit int, window time.Duration) {
	g.mu.Lock()
	g.limit = limit
	g.window = window
	g.mu.Unlock()
}

var (
	loginGuard    = newAttemptGuard(defaultLoginMaxFailures, defaultLoginFailWindow)
	registerGuard = newAttemptGuard(defaultRegisterLimitPerHour, time.Hour)
)

func loginKey(ip, account string) string {
	return strings.TrimSpace(ip) + "|" + strings.ToLower(strings.TrimSpace(account))
}

// LoginAttemptAllowed 在登录校验前检查 IP+账号 的失败次数是否超限。
func LoginAttemptAllowed(ip, account string) bool {
	settings := LoadSettings()
	refreshAttemptGuard(loginGuard, settings.LoginMaxFailures, settings.LoginFailWindow)
	return !loginGuard.blocked(loginKey(ip, account))
}

// MarkLoginFailure 记录一次登录失败。
func MarkLoginFailure(ip, account string) {
	settings := LoadSettings()
	refreshAttemptGuard(loginGuard, settings.LoginMaxFailures, settings.LoginFailWindow)
	loginGuard.recordFailure(loginKey(ip, account))
}

// ClearLoginFailures 登录成功后清空失败计数。
func ClearLoginFailures(ip, account string) {
	loginGuard.reset(loginKey(ip, account))
}

// AllowRegister 对注册接口按 IP 做频率限制。
func AllowRegister(ip string) bool {
	settings := LoadSettings()
	refreshAttemptGuard(registerGuard, settings.RegisterLimitPerHour, time.Hour)
	return registerGuard.consume(strings.TrimSpace(ip))
}

package chat

import (
	"sync"
	"time"
)

type bucket struct {
	tokens   float64
	lastSeen time.Time
}

// UserLimiter 是每用户令牌桶限流器，默认每秒补充 1 条、突发 5 条。
type UserLimiter struct {
	mu      sync.Mutex
	buckets map[int64]*bucket
	rate    float64
	burst   float64
	now     func() time.Time
}

func NewUserLimiter(ratePerSecond float64, burst int) *UserLimiter {
	if ratePerSecond <= 0 {
		ratePerSecond = 1
	}
	if burst <= 0 {
		burst = 5
	}
	return &UserLimiter{
		buckets: make(map[int64]*bucket),
		rate:    ratePerSecond,
		burst:   float64(burst),
		now:     time.Now,
	}
}

func (l *UserLimiter) Allow(uid int64) bool {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.buckets) > 5000 {
		for key, b := range l.buckets {
			if now.Sub(b.lastSeen) > 10*time.Minute {
				delete(l.buckets, key)
			}
		}
	}

	b, ok := l.buckets[uid]
	if !ok {
		l.buckets[uid] = &bucket{tokens: l.burst - 1, lastSeen: now}
		return true
	}
	elapsed := now.Sub(b.lastSeen).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * l.rate
		if b.tokens > l.burst {
			b.tokens = l.burst
		}
		b.lastSeen = now
	}
	if b.tokens < 1 {
		return false
	}
	b.tokens -= 1
	return true
}

// ConnLimiter 限制每个 IP 的并发 WebSocket 连接数。
type ConnLimiter struct {
	mu     sync.Mutex
	counts map[string]int
	max    int
}

func NewConnLimiter(maxPerIP int) *ConnLimiter {
	if maxPerIP <= 0 {
		maxPerIP = 10
	}
	return &ConnLimiter{counts: make(map[string]int), max: maxPerIP}
}

func (l *ConnLimiter) Acquire(ip string) bool {
	if ip == "" {
		ip = "unknown"
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.counts[ip] >= l.max {
		return false
	}
	l.counts[ip]++
	return true
}

func (l *ConnLimiter) Release(ip string) {
	if ip == "" {
		ip = "unknown"
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.counts[ip] <= 1 {
		delete(l.counts, ip)
		return
	}
	l.counts[ip]--
}

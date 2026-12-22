package middleware

import (
	"blog/dao/auth"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateLimitBucket struct {
	tokens   float64
	lastSeen time.Time
}

// RateLimiter 是按字符串键的令牌桶限流器，供新增受限接口复用。
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*rateLimitBucket
	rate    float64
	burst   float64
	now     func() time.Time
}

func NewRateLimiter(ratePerSecond float64, burst int) *RateLimiter {
	if ratePerSecond <= 0 {
		ratePerSecond = 1
	}
	if burst <= 0 {
		burst = 5
	}
	return &RateLimiter{
		buckets: make(map[string]*rateLimitBucket),
		rate:    ratePerSecond,
		burst:   float64(burst),
		now:     time.Now,
	}
}

func (l *RateLimiter) Allow(key string) bool {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.buckets) > 5000 {
		for k, b := range l.buckets {
			if now.Sub(b.lastSeen) > 10*time.Minute {
				delete(l.buckets, k)
			}
		}
	}

	b, ok := l.buckets[key]
	if !ok {
		l.buckets[key] = &rateLimitBucket{tokens: l.burst - 1, lastSeen: now}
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

var scopeRateLimiters sync.Map // map[string]*RateLimiter

func scopedRateLimiter(scope string, ratePerSecond float64, burst int) *RateLimiter {
	if existing, ok := scopeRateLimiters.Load(scope); ok {
		return existing.(*RateLimiter)
	}
	limiter := NewRateLimiter(ratePerSecond, burst)
	actual, _ := scopeRateLimiters.LoadOrStore(scope, limiter)
	return actual.(*RateLimiter)
}

func abortRateLimited(c *gin.Context, msg string) {
	c.AbortWithStatusJSON(429, gin.H{"code": 429, "msg": msg})
}

// RateLimitIP 按客户端 IP 做令牌桶限流。
func RateLimitIP(scope string, ratePerSecond float64, burst int) gin.HandlerFunc {
	limiter := scopedRateLimiter(scope, ratePerSecond, burst)
	return func(c *gin.Context) {
		if !limiter.Allow("ip:" + c.ClientIP()) {
			abortRateLimited(c, "操作过于频繁，请稍后再试")
			return
		}
		c.Next()
	}
}

// RateLimitUser 已登录时按用户 ID 限流，未登录时退化为按 IP 限流。
func RateLimitUser(scope string, ratePerSecond float64, burst int) gin.HandlerFunc {
	limiter := scopedRateLimiter(scope, ratePerSecond, burst)
	return func(c *gin.Context) {
		key := "ip:" + c.ClientIP()
		if info, ok := auth.Get(c); ok && info.UID > 0 {
			key = "u:" + strconv.FormatInt(info.UID, 10)
		}
		if !limiter.Allow(key) {
			abortRateLimited(c, "操作过于频繁，请稍后再试")
			return
		}
		c.Next()
	}
}

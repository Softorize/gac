package ratelimit

import (
	"sync"
	"time"
)

// GA4 API default quotas.
const (
	DefaultHourlyQuota = 1250
	DefaultDailyQuota  = 25000
)

// Limiter implements a token bucket rate limiter for GA4 API quotas.
type Limiter struct {
	mu sync.Mutex

	hourlyTokens int
	hourlyMax    int
	hourlyReset  time.Time

	dailyTokens int
	dailyMax    int
	dailyReset  time.Time
}

// New creates a new rate limiter with default GA4 quotas.
func New() *Limiter {
	now := time.Now()
	return &Limiter{
		hourlyTokens: DefaultHourlyQuota,
		hourlyMax:    DefaultHourlyQuota,
		hourlyReset:  now.Add(time.Hour),
		dailyTokens:  DefaultDailyQuota,
		dailyMax:     DefaultDailyQuota,
		dailyReset:   now.Add(24 * time.Hour),
	}
}

// NewWithQuotas creates a limiter with custom quotas.
func NewWithQuotas(hourly, daily int) *Limiter {
	now := time.Now()
	return &Limiter{
		hourlyTokens: hourly,
		hourlyMax:    hourly,
		hourlyReset:  now.Add(time.Hour),
		dailyTokens:  daily,
		dailyMax:     daily,
		dailyReset:   now.Add(24 * time.Hour),
	}
}

// Acquire attempts to consume one token. Returns true if allowed.
func (l *Limiter) Acquire() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	l.maybeReset(now)

	if l.hourlyTokens <= 0 || l.dailyTokens <= 0 {
		return false
	}

	l.hourlyTokens--
	l.dailyTokens--
	return true
}

// WaitUntilAvailable returns the duration until a token will be available.
// Returns 0 if tokens are available now.
func (l *Limiter) WaitUntilAvailable() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	l.maybeReset(now)

	if l.hourlyTokens > 0 && l.dailyTokens > 0 {
		return 0
	}

	if l.dailyTokens <= 0 {
		return l.dailyReset.Sub(now)
	}

	return l.hourlyReset.Sub(now)
}

// Remaining returns the current hourly and daily token counts.
func (l *Limiter) Remaining() (hourly, daily int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	l.maybeReset(now)

	return l.hourlyTokens, l.dailyTokens
}

func (l *Limiter) maybeReset(now time.Time) {
	if now.After(l.hourlyReset) {
		l.hourlyTokens = l.hourlyMax
		l.hourlyReset = now.Add(time.Hour)
	}
	if now.After(l.dailyReset) {
		l.dailyTokens = l.dailyMax
		l.dailyReset = now.Add(24 * time.Hour)
	}
}

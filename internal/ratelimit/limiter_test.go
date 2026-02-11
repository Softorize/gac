package ratelimit

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLimiterAcquire(t *testing.T) {
	l := NewWithQuotas(3, 10)

	// Should acquire 3 hourly tokens.
	assert.True(t, l.Acquire())
	assert.True(t, l.Acquire())
	assert.True(t, l.Acquire())

	// 4th should fail (hourly exhausted).
	assert.False(t, l.Acquire())
}

func TestLimiterRemaining(t *testing.T) {
	l := NewWithQuotas(5, 100)

	hourly, daily := l.Remaining()
	assert.Equal(t, 5, hourly)
	assert.Equal(t, 100, daily)

	l.Acquire()
	l.Acquire()

	hourly, daily = l.Remaining()
	assert.Equal(t, 3, hourly)
	assert.Equal(t, 98, daily)
}

func TestLimiterDailyExhaustion(t *testing.T) {
	l := NewWithQuotas(100, 3)

	assert.True(t, l.Acquire())
	assert.True(t, l.Acquire())
	assert.True(t, l.Acquire())
	assert.False(t, l.Acquire()) // Daily exhausted.
}

func TestLimiterWaitUntilAvailable(t *testing.T) {
	l := NewWithQuotas(5, 100)

	// Tokens available, should return 0.
	d := l.WaitUntilAvailable()
	assert.Equal(t, d.Nanoseconds(), int64(0))

	// Exhaust hourly.
	for i := 0; i < 5; i++ {
		l.Acquire()
	}

	// Should return positive duration (until hourly reset).
	d = l.WaitUntilAvailable()
	assert.Greater(t, d.Nanoseconds(), int64(0))
}

func TestLimiterDefaults(t *testing.T) {
	l := New()
	hourly, daily := l.Remaining()
	assert.Equal(t, DefaultHourlyQuota, hourly)
	assert.Equal(t, DefaultDailyQuota, daily)
}

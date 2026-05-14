package support

import (
	"fmt"
	"math"
	"sync"
	"time"
)

type LoginAttemptLimiter struct {
	mu            sync.Mutex
	attempts      map[string]*loginAttemptState
	maxFailures   int
	window        time.Duration
	blockDuration time.Duration
	now           func() time.Time
}

type loginAttemptState struct {
	Failures     int
	WindowStart  time.Time
	BlockedUntil time.Time
}

func NewLoginAttemptLimiter(maxFailures int, window, blockDuration time.Duration) *LoginAttemptLimiter {
	if maxFailures <= 0 {
		maxFailures = 8
	}
	if window <= 0 {
		window = 10 * time.Minute
	}
	if blockDuration <= 0 {
		blockDuration = 15 * time.Minute
	}
	return &LoginAttemptLimiter{
		attempts:      map[string]*loginAttemptState{},
		maxFailures:   maxFailures,
		window:        window,
		blockDuration: blockDuration,
		now:           time.Now,
	}
}

func (l *LoginAttemptLimiter) Allow(key string) error {
	now := l.now()

	l.mu.Lock()
	defer l.mu.Unlock()

	state := l.attempts[key]
	if state == nil {
		return nil
	}
	if state.BlockedUntil.After(now) {
		return l.blockedError(state.BlockedUntil, now)
	}
	if now.Sub(state.WindowStart) > l.window {
		delete(l.attempts, key)
	}
	return nil
}

func (l *LoginAttemptLimiter) RecordFailure(key string) error {
	now := l.now()

	l.mu.Lock()
	defer l.mu.Unlock()

	state := l.attempts[key]
	if state == nil || now.Sub(state.WindowStart) > l.window {
		state = &loginAttemptState{WindowStart: now}
		l.attempts[key] = state
	}
	state.Failures++
	if state.Failures >= l.maxFailures {
		state.BlockedUntil = now.Add(l.blockDuration)
		return l.blockedError(state.BlockedUntil, now)
	}
	return nil
}

func (l *LoginAttemptLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

func (l *LoginAttemptLimiter) blockedError(blockedUntil, now time.Time) error {
	seconds := int(math.Ceil(blockedUntil.Sub(now).Seconds()))
	if seconds < 1 {
		seconds = 1
	}
	return TooManyRequests("登录尝试过于频繁，请稍后再试", fmt.Sprintf("请等待约 %d 秒后再尝试登录", seconds))
}

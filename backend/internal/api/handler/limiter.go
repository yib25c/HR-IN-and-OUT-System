package handlers

import (
	"sync"
	"time"
)

// failureLimiter 限制每個 key 在一段時間內的失敗次數。
// 先 reserve 再驗證，並行送出大量請求也無法超過上限；驗證成功後再 release / reset。
// 計數存在記憶體：重啟會歸零，多個實例各自計算。擴展成多實例時應改用 Redis。
type failureLimiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	entries map[string]*failureEntry
	sweepAt time.Time
	now     func() time.Time
}

type failureEntry struct {
	count   int
	expires time.Time
}

func newFailureLimiter(max int, window time.Duration) *failureLimiter {
	return &failureLimiter{max: max, window: window, entries: map[string]*failureEntry{}, now: time.Now}
}

func (l *failureLimiter) reserve(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()

	// 定期清掉過期的 key，避免記憶體無限成長
	if now.After(l.sweepAt) {
		for k, e := range l.entries {
			if now.After(e.expires) {
				delete(l.entries, k)
			}
		}
		l.sweepAt = now.Add(time.Minute)
	}

	e := l.entries[key]
	if e == nil || now.After(e.expires) {
		e = &failureEntry{expires: now.Add(l.window)}
		l.entries[key] = e
	}
	if e.count >= l.max {
		return false
	}
	e.count++
	return true
}

func (l *failureLimiter) release(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e := l.entries[key]; e != nil && e.count > 0 {
		e.count--
	}
}

func (l *failureLimiter) reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

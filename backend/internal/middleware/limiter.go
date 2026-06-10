package middleware

import (
	"net/http"
	"sync"
	"time"

	"gitua/pkg/response"

	"github.com/gin-gonic/gin"
)

type rateEntry struct {
	count    int
	windowStart time.Time
}

var (
	rateStore   = make(map[string]*rateEntry)
	rateStoreMu sync.Mutex
)

func init() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			rateStoreMu.Lock()
			now := time.Now()
			for k, v := range rateStore {
				if now.Sub(v.windowStart) > 10*time.Minute {
					delete(rateStore, k)
				}
			}
			rateStoreMu.Unlock()
		}
	}()
}

func init() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			rateStoreMu.Lock()
			now := time.Now()
			for k, v := range rateStore {
				if now.Sub(v.windowStart) > 10*time.Minute {
					delete(rateStore, k)
				}
			}
			rateStoreMu.Unlock()
		}
	}()
}

// RateLimit returns middleware that limits requests per minute per client IP
func RateLimit(maxRequests int, perWindow time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.ClientIP() + ":" + c.FullPath()

		rateStoreMu.Lock()
		entry, exists := rateStore[key]
		now := time.Now()

		if !exists || now.Sub(entry.windowStart) > perWindow {
			entry = &rateEntry{count: 1, windowStart: now}
			rateStore[key] = entry
			rateStoreMu.Unlock()
			c.Next()
			return
		}

		entry.count++
		if entry.count > maxRequests {
			rateStoreMu.Unlock()
			response.Fail(c, http.StatusTooManyRequests, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		rateStoreMu.Unlock()
		c.Next()
	}
}

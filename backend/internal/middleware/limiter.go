package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateEntry struct {
	count       int
	windowStart time.Time
}

var (
	rateStore   = make(map[string]*rateEntry)
	rateStoreMu sync.Mutex
)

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
		rateStoreMu.Unlock()

		if entry.count > maxRequests {
			c.AbortWithStatusJSON(429, gin.H{"code": 429, "msg": "Too many requests, please try again later"})
			return
		}
		c.Next()
	}
}

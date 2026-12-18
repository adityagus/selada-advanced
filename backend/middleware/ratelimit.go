package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type rateLimitEntry struct {
	count       int
	windowStart time.Time
}

// LoginRateLimitMiddleware limits requests per client IP within the given window.
func LoginRateLimitMiddleware(maxAttempts int, window time.Duration) gin.HandlerFunc {
	var (
		mu      sync.Mutex
		entries = make(map[string]*rateLimitEntry)
	)

	return func(c *gin.Context) {
		fmt.Println("ini isi nya apa", c)
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		// Opportunistically clean expired entries when map grows
		if len(entries) > 1000 {
			for k, v := range entries {
				if now.Sub(v.windowStart) >= window {
					delete(entries, k)
				}
			}
		}

		entry, exists := entries[ip]
		if !exists || now.Sub(entry.windowStart) >= window {
			entries[ip] = &rateLimitEntry{
				count:       1,
				windowStart: now,
			}
			mu.Unlock()
			c.Next()
			return
		}

		if entry.count >= maxAttempts {
			retryAfter := int((window - now.Sub(entry.windowStart)).Seconds()) + 1
			if retryAfter < 1 {
				retryAfter = 1
			}
			mu.Unlock()
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Terlalu banyak percobaan login. Silakan coba lagi beberapa saat.",
			})
			c.Abort()
			return
		}

		entry.count++
		mu.Unlock()
		c.Next()
	}
}

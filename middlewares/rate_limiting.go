package middlewares

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

var clientLimits = map[string]time.Time{}

func RateLimiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		if lastTime, exists := clientLimits[ip]; exists {
			if now.Sub(lastTime) < 2*time.Second { // limit: 1 request per 2 seconds
				c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
				c.Abort()
				return
			}
		}

		clientLimits[ip] = now
		c.Next()
	}
}

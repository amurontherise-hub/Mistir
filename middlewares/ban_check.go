package middlewares

import (
	"context"
	"net/http"
	"time"

	"mistir/db"

	"github.com/gin-gonic/gin"
)

func CheckBan() gin.HandlerFunc {
	return func(c *gin.Context) {

		userID, exists := c.Get("user_id")
		if !exists {
			c.Next()
			return
		}

		var bannedUntil *time.Time

		err := db.DB.QueryRow(context.Background(),
			"SELECT banned_until FROM banned_users WHERE user_id=$1",
			userID,
		).Scan(&bannedUntil)

		if err == nil {

			if bannedUntil == nil || bannedUntil.After(time.Now()) {

				c.JSON(http.StatusForbidden, gin.H{
					"error": "You are banned from posting",
				})

				c.Abort()
				return
			}
		}

		c.Next()
	}
}

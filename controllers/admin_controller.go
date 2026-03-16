package controllers

import (
	"context"
	"mistir/db"

	"github.com/gin-gonic/gin"
)

func BanUser(c *gin.Context) {

	var body struct {
		UserID int    `json:"user_id"`
		Reason string `json:"reason"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	_, err := db.DB.Exec(context.Background(),
		"INSERT INTO banned_users (user_id, reason) VALUES ($1,$2)",
		body.UserID,
		body.Reason,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": "ban failed"})
		return
	}

	c.JSON(200, gin.H{"status": "user banned"})
}

package controllers

import (
	"context"
	"log"
	"mistir/db"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ReportItem(c *gin.Context) {
	var body struct {
		TargetType string `json:"target_type"` // "post" or "comment"
		TargetID   int    `json:"target_id"`
		Reason     string `json:"reason"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	_, err := db.DB.Exec(context.Background(),
		"INSERT INTO reports (target_type, target_id, reason) VALUES ($1, $2, $3)",
		body.TargetType, body.TargetID, body.Reason)
	if err != nil {
		log.Println("DB insert error:", err)
		c.JSON(500, gin.H{"error": "Database error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "report submitted"})
}

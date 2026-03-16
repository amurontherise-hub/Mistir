package controllers

import (
	"context"
	"log"
	"mistir/db"
	"mistir/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// POST a new comment
func PostComment(c *gin.Context) {
	confessionID := c.Param("id")
	var body struct {
		Text     string `json:"text"`
		ParentID *int   `json:"parent_id"` // optional
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	_, err := db.DB.Exec(context.Background(),
		"INSERT INTO comments (confession_id, text, parent_id) VALUES ($1, $2, $3)",
		confessionID, body.Text, body.ParentID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Database error"})
		return
	}

	// Increment comment_count only for top-level comments
	if body.ParentID == nil {
		_, err = db.DB.Exec(context.Background(),
			"UPDATE confessions SET comment_count = comment_count + 1 WHERE id = $1", confessionID)
		if err != nil {
			log.Println("Failed to update comment count:", err)
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "comment added"})
}

// GET comments for a confession
func GetComments(c *gin.Context) {
	confessionID := c.Param("id")

	// Fetch all top-level comments
	rows, err := db.DB.Query(context.Background(),
		"SELECT id, text, parent_id, upvotes, downvotes, created_at FROM comments WHERE confession_id = $1 AND parent_id IS NULL ORDER BY created_at ASC",
		confessionID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Database error"})
		return
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var comm models.Comment
		err := rows.Scan(&comm.ID, &comm.Text, &comm.ParentID, &comm.Upvotes, &comm.Downvotes, &comm.CreatedAt)
		if err != nil {
			c.JSON(500, gin.H{"error": "Database error"})
			return
		}

		// Fetch replies for this comment
		replyRows, _ := db.DB.Query(context.Background(),
			"SELECT id, text, parent_id, upvotes, downvotes, created_at FROM comments WHERE parent_id = $1 ORDER BY created_at ASC", comm.ID)
		var replies []models.Comment
		for replyRows.Next() {
			var r models.Comment
			replyRows.Scan(&r.ID, &r.Text, &r.ParentID, &r.Upvotes, &r.Downvotes, &r.CreatedAt)
			replies = append(replies, r)
		}
		replyRows.Close()

		comm.Replies = replies
		comments = append(comments, comm)
	}

	c.JSON(http.StatusOK, comments)
}

// POST vote on comment
func VoteComment(c *gin.Context) {
	commentID := c.Param("id")
	var body struct {
		Vote string `json:"vote"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	var sql string
	if body.Vote == "up" {
		sql = "UPDATE comments SET upvotes = upvotes + 1 WHERE id = $1 RETURNING upvotes, downvotes"
	} else if body.Vote == "down" {
		sql = "UPDATE comments SET downvotes = downvotes + 1 WHERE id = $1 RETURNING upvotes, downvotes"
	} else {
		c.JSON(400, gin.H{"error": "Vote must be 'up' or 'down'"})
		return
	}

	var upvotes, downvotes int
	err := db.DB.QueryRow(context.Background(), sql, commentID).Scan(&upvotes, &downvotes)
	if err != nil {
		c.JSON(500, gin.H{"error": "Database error"})
		return
	}

	c.JSON(200, gin.H{"upvotes": upvotes, "downvotes": downvotes})
}

package controllers

import (
	"context"
	"log"
	"mistir/db"
	"mistir/models"
	"strings"

	// "mistir/models"
	"mistir/services"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// POST new confession (text + optional image)
// PostConfession godoc
// @Summary Create confession
// @Description Post a new confession with optional image and tags
// @Tags confessions
// @Accept multipart/form-data
// @Produce json
// @Param text formData string true "Confession text"
// @Param community_id formData int false "Community ID"
// @Param tags formData string false "Comma-separated tags"
// @Param image formData file false "Optional image file"
// @Success 200 {object} object{status=string}
// @Failure 400 {object} object{error=string}
// @Failure 500 {object} object{error=string}
// @Security BearerAuth
// @Router /confessions [post]
func PostConfession(c *gin.Context) {

	userID := c.GetInt("user_id") // ← THIS IS THE AUTH USER

	text := c.PostForm("text")
	communityIDStr := c.PostForm("community_id")
	communityID, _ := strconv.Atoi(communityIDStr)

	// If no community specified, use user's default university
	if communityID == 0 {
		err := db.DB.QueryRow(context.Background(),
			"SELECT university_id FROM users WHERE id = $1", userID).Scan(&communityID)
		if err != nil {
			c.JSON(500, gin.H{"error": "Database error"})
			return
		}
	}
	tagsStr := c.PostForm("tags")
	var tags []string
	if tagsStr != "" {
		tags = strings.Split(tagsStr, ",")
		for i, t := range tags {
			tags[i] = strings.TrimSpace(t)
		}
	}

	// Get tag IDs from names
	var tagIDs []int
	if len(tags) > 0 {
		placeholders := make([]string, len(tags))
		args := make([]interface{}, len(tags))
		for i, tag := range tags {
			placeholders[i] = "$" + strconv.Itoa(i+1)
			args[i] = tag
		}
		query := "SELECT id FROM tags WHERE name IN (" + strings.Join(placeholders, ",") + ")"
		rows, err := db.DB.Query(context.Background(), query, args...)
		if err != nil {
			log.Println("tag query error:", err)
			c.JSON(500, gin.H{"error": "Database error"})
			return
		}
		defer rows.Close()
		for rows.Next() {
			var id int
			rows.Scan(&id)
			tagIDs = append(tagIDs, id)
		}
	}

	file, _ := c.FormFile("image")
	var imageURL string

	if file != nil {
		tempPath := "./temp_" + file.Filename
		if err := c.SaveUploadedFile(file, tempPath); err != nil {
			c.JSON(500, gin.H{"error": "Failed to save image"})
			return
		}

		imageURL, _ = services.UploadImage(tempPath)
		os.Remove(tempPath)
	}

	var confessionID int
	tx, err := db.DB.Begin(context.Background())
	if err != nil {
		log.Println("tx begin error:", err)
		c.JSON(500, gin.H{"error": "Database error"})
		return
	}
	defer tx.Rollback(context.Background())

	err = tx.QueryRow(context.Background(),
		"INSERT INTO confessions (text, image_url, user_id, community_id, upvotes, downvotes) VALUES ($1, $2, $3, $4, 0, 0) RETURNING id",
		text, imageURL, userID, communityID,
	).Scan(&confessionID)

	if err != nil {
		log.Println("DB insert error:", err)
		c.JSON(500, gin.H{"error": "Database error"})
		return
	}

	// Insert tags
	for _, tagID := range tagIDs {
		_, err := tx.Exec(context.Background(),
			"INSERT INTO confession_tags (confession_id, tag_id) VALUES ($1, $2)",
			confessionID, tagID)
		if err != nil {
			log.Println("tag insert error:", err)
			c.JSON(500, gin.H{"error": "Database error"})
			return
		}
	}

	err = tx.Commit(context.Background())
	if err != nil {
		log.Println("tx commit error:", err)
		c.JSON(500, gin.H{"error": "Database error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "confession received"})
}

// GET all confessions
// GetConfessions godoc
// @Summary Get confessions
// @Description Retrieve paginated list of confessions
// @Tags confessions
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param tag query string false "Filter by tag"
// @Param sort query string false "Sort by 'hot' or default"
// @Success 200 {array} models.Confession
// @Router /confessions [get]
func GetConfessions(c *gin.Context) {

	pageStr := c.DefaultQuery("page", "1")
	page, _ := strconv.Atoi(pageStr)

	limit := 20
	offset := (page - 1) * limit

	tag := c.Query("tag")
	sort := c.Query("sort")

	var orderBy string
	if sort == "hot" {
		orderBy = "((upvotes - downvotes)::float / (EXTRACT(EPOCH FROM (NOW() - created_at))/3600 + 2)) DESC"
	} else {
		orderBy = "created_at DESC"
	}

	var rows pgx.Rows
	var err error

	if tag != "" {
		rows, err = db.DB.Query(context.Background(), `
		SELECT c.id, c.text, c.image_url, c.upvotes, c.downvotes, c.comment_count, c.created_at, c.reaction_counts, COALESCE(ARRAY_AGG(t.name), '{}') as tags
		FROM confessions c
		JOIN confession_tags ct ON c.id = ct.confession_id
		JOIN tags t ON ct.tag_id = t.id
		WHERE t.name = $1
		GROUP BY c.id
		ORDER BY `+orderBy+`
		LIMIT $2 OFFSET $3
		`, tag, limit, offset)
	} else {
		rows, err = db.DB.Query(context.Background(), `
		SELECT c.id, c.text, c.image_url, c.upvotes, c.downvotes, c.comment_count, c.created_at, c.reaction_counts, COALESCE(ARRAY_AGG(t.name), '{}') as tags
		FROM confessions c
		LEFT JOIN confession_tags ct ON c.id = ct.confession_id
		LEFT JOIN tags t ON ct.tag_id = t.id
		GROUP BY c.id
		ORDER BY `+orderBy+`
		LIMIT $1 OFFSET $2
		`, limit, offset)
	}

	if err != nil {
		c.JSON(500, gin.H{"error": "database error"})
		return
	}

	defer rows.Close()

	var confessions []models.Confession

	for rows.Next() {

		var conf models.Confession
		var tags []string

		err := rows.Scan(&conf.ID, &conf.Text, &conf.ImageURL, &conf.Upvotes, &conf.Downvotes, &conf.CommentCount, &conf.CreatedAt, &conf.ReactionCounts, &tags)
		if err != nil {
			c.JSON(500, gin.H{"error": "database error"})
			return
		}

		conf.Tags = tags
		confessions = append(confessions, conf)
	}

	c.JSON(200, confessions)
}

// GET all communities
// GetCommunities godoc
// @Summary Get communities
// @Description Retrieve list of all communities
// @Tags communities
// @Accept json
// @Produce json
// @Success 200 {array} object{id=int,name=string,description=string}
// @Router /communities [get]
func GetCommunities(c *gin.Context) {
	rows, err := db.DB.Query(context.Background(), "SELECT id, name, description FROM communities ORDER BY name")
	if err != nil {
		c.JSON(500, gin.H{"error": "database error"})
		return
	}
	defer rows.Close()

	var communities []gin.H
	for rows.Next() {
		var id int
		var name, description string
		rows.Scan(&id, &name, &description)
		communities = append(communities, gin.H{"id": id, "name": name, "description": description})
	}

	c.JSON(200, communities)
}

// GET confessions for a specific community
func GetCommunityConfessions(c *gin.Context) {
	communityIDStr := c.Param("id")
	communityID, err := strconv.Atoi(communityIDStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid community id"})
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	page, _ := strconv.Atoi(pageStr)
	limit := 20
	offset := (page - 1) * limit

	sort := c.Query("sort")
	var orderBy string
	if sort == "hot" {
		orderBy = "((upvotes - downvotes)::float / (EXTRACT(EPOCH FROM (NOW() - c.created_at))/3600 + 2)) DESC"
	} else {
		orderBy = "c.created_at DESC"
	}

	rows, err := db.DB.Query(context.Background(), `
		SELECT c.id, c.text, c.image_url, c.upvotes, c.downvotes, c.comment_count, c.created_at, c.reaction_counts, COALESCE(ARRAY_AGG(t.name), '{}') as tags
		FROM confessions c
		LEFT JOIN confession_tags ct ON c.id = ct.confession_id
		LEFT JOIN tags t ON ct.tag_id = t.id
		WHERE c.community_id = $1
		GROUP BY c.id
		ORDER BY `+orderBy+`
		LIMIT $2 OFFSET $3
	`, communityID, limit, offset)

	if err != nil {
		c.JSON(500, gin.H{"error": "database error"})
		return
	}
	defer rows.Close()

	var confessions []models.Confession
	for rows.Next() {
		var conf models.Confession
		var tags []string
		err := rows.Scan(&conf.ID, &conf.Text, &conf.ImageURL, &conf.Upvotes, &conf.Downvotes, &conf.CommentCount, &conf.CreatedAt, &conf.ReactionCounts, &tags)
		if err != nil {
			c.JSON(500, gin.H{"error": "database error"})
			return
		}
		conf.Tags = tags
		confessions = append(confessions, conf)
	}

	c.JSON(200, confessions)
}

// POST vote on confession
func VoteConfession(c *gin.Context) {

	userID := c.GetInt("user_id")
	confessionID := c.Param("id")

	var body struct {
		Vote int `json:"vote"` // 1 or -1
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	tx, err := db.DB.Begin(context.Background())
	if err != nil {
		c.JSON(500, gin.H{"error": "transaction error"})
		return
	}

	var existingVote int

	err = tx.QueryRow(context.Background(),
		"SELECT vote_type FROM confession_votes WHERE user_id=$1 AND confession_id=$2",
		userID, confessionID).Scan(&existingVote)

	if err != nil {

		// No vote exists → insert new vote
		_, err = tx.Exec(context.Background(),
			"INSERT INTO confession_votes (user_id, confession_id, vote_type) VALUES ($1,$2,$3)",
			userID, confessionID, body.Vote)

		if body.Vote == 1 {
			tx.Exec(context.Background(),
				"UPDATE confessions SET upvotes = upvotes + 1 WHERE id=$1",
				confessionID)
		} else {
			tx.Exec(context.Background(),
				"UPDATE confessions SET downvotes = downvotes + 1 WHERE id=$1",
				confessionID)
		}

	} else {

		// Vote exists → update vote
		if existingVote == body.Vote {

			c.JSON(200, gin.H{"status": "vote unchanged"})
			tx.Rollback(context.Background())
			return
		}

		_, err = tx.Exec(context.Background(),
			"UPDATE confession_votes SET vote_type=$1 WHERE user_id=$2 AND confession_id=$3",
			body.Vote, userID, confessionID)

		if existingVote == 1 {
			tx.Exec(context.Background(),
				"UPDATE confessions SET upvotes = upvotes - 1 WHERE id=$1",
				confessionID)
		} else {
			tx.Exec(context.Background(),
				"UPDATE confessions SET downvotes = downvotes - 1 WHERE id=$1",
				confessionID)
		}

		if body.Vote == 1 {
			tx.Exec(context.Background(),
				"UPDATE confessions SET upvotes = upvotes + 1 WHERE id=$1",
				confessionID)
		} else {
			tx.Exec(context.Background(),
				"UPDATE confessions SET downvotes = downvotes + 1 WHERE id=$1",
				confessionID)
		}
	}

	tx.Commit(context.Background())

	c.JSON(200, gin.H{"status": "vote recorded"})
}

func PinConfession(c *gin.Context) {
	confessionID := c.Param("id")
	var body struct {
		Pinned bool `json:"pinned"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	_, err := db.DB.Exec(context.Background(),
		"UPDATE confessions SET pinned = $1 WHERE id = $2", body.Pinned, confessionID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Database error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "pinned status updated"})
}

func GetTrendingConfessions(c *gin.Context) {

	communityIDStr := c.Query("community_id")
	var rows pgx.Rows
	var err error

	if communityIDStr != "" {
		communityID, _ := strconv.Atoi(communityIDStr)
		rows, err = db.DB.Query(context.Background(), `
		SELECT
		 id,
		 text,
		 image_url,
		 upvotes,
		 downvotes,
		 created_at,
		 reaction_counts,
		 ((upvotes - downvotes)::float / (EXTRACT(EPOCH FROM (NOW() - created_at))/3600 + 2)) AS hot_score
		FROM confessions
		WHERE community_id = $1
		ORDER BY hot_score DESC
		LIMIT 50
		`, communityID)
	} else {
		rows, err = db.DB.Query(context.Background(), `
		SELECT
		 id,
		 text,
		 image_url,
		 upvotes,
		 downvotes,
		 created_at,
		 reaction_counts,
		 ((upvotes - downvotes)::float / (EXTRACT(EPOCH FROM (NOW() - created_at))/3600 + 2)) AS hot_score
		FROM confessions
		ORDER BY hot_score DESC
		LIMIT 50
		`)
	}

	if err != nil {
		c.JSON(500, gin.H{"error": "database error"})
		return
	}

	defer rows.Close()

	var confessions []map[string]interface{}

	for rows.Next() {

		var id int
		var text string
		var imageURL string
		var upvotes int
		var downvotes int
		var createdAt string
		var score float64

		rows.Scan(&id, &text, &imageURL, &upvotes, &downvotes, &createdAt, &score)

		confessions = append(confessions, gin.H{
			"id":         id,
			"text":       text,
			"image":      imageURL,
			"upvotes":    upvotes,
			"downvotes":  downvotes,
			"created_at": createdAt,
			"hot_score":  score,
		})
	}

	c.JSON(200, confessions)
}

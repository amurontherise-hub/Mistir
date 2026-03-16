package models

import "time"

type Confession struct {
	ID             int            `json:"id"`
	Text           string         `json:"text"`
	ImageURL       string         `json:"image_url,omitempty"`
	Upvotes        int            `json:"upvotes"`
	Downvotes      int            `json:"downvotes"`
	CommentCount   int            `json:"comment_count"`
	CreatedAt      time.Time      `json:"created_at,omitempty"`
	Tags           []string       `json:"tags"`
	ReactionCounts map[string]int `json:"reaction_counts,omitempty"`
}

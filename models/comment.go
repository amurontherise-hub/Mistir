package models

import "time"

type Comment struct {
	ID           int       `json:"id"`
	ConfessionID int       `json:"confession_id"`
	Text         string    `json:"text"`
	ParentID     *int      `json:"parent_id,omitempty"` // pointer, optional
	Upvotes      int       `json:"upvotes"`
	Downvotes    int       `json:"downvotes"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
	Replies      []Comment `json:"replies,omitempty"` // will hold replies when fetching
}

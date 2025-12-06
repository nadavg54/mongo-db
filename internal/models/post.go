package models

import "time"

// Post represents a blog post
type Post struct {
	ID          string    `json:"id" bson:"_id,omitempty"`
	Title       string    `json:"title" bson:"title"`
	Content     string    `json:"content" bson:"content"`
	AuthorID    string    `json:"author_id" bson:"author_id"`
	AuthorName  string    `json:"author_name" bson:"author_name,omitempty"` // Denormalized for performance
	Slug        string    `json:"slug" bson:"slug"`
	Tags        []string  `json:"tags" bson:"tags,omitempty"`
	Categories  []string  `json:"categories" bson:"categories,omitempty"`
	Published   bool      `json:"published" bson:"published"`
	ViewCount   int       `json:"view_count" bson:"view_count"`
	CreatedAt   time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" bson:"updated_at"`
}

// PostWithComments includes embedded comments (for MongoDB embedding strategy)
type PostWithComments struct {
	Post
	Comments []Comment `json:"comments" bson:"comments,omitempty"`
}


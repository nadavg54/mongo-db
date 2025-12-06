package models

// PostStats represents statistics for a blog post
type PostStats struct {
	PostID     string `json:"post_id"`
	ViewCount  int    `json:"view_count"`
	CommentCount int  `json:"comment_count"`
}

// PopularPost represents a popular post with its stats
type PopularPost struct {
	PostID      string `json:"post_id"`
	Title       string `json:"title"`
	ViewCount   int    `json:"view_count"`
	CommentCount int   `json:"comment_count"`
}

// TagStats represents statistics for tags
type TagStats struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// CategoryStats represents statistics for categories
type CategoryStats struct {
	Category string `json:"category"`
	Count    int    `json:"count"`
}


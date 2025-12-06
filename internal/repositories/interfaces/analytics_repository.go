package interfaces

import (
	"context"
	"mongo-db/internal/models"
)

// AnalyticsRepository defines the interface for analytics operations
// This will demonstrate the power of MongoDB aggregation vs SQL queries
type AnalyticsRepository interface {
	// GetPostStats retrieves statistics for a specific post
	GetPostStats(ctx context.Context, postID string) (*models.PostStats, error)

	// GetPopularPosts retrieves the most popular posts
	GetPopularPosts(ctx context.Context, limit int) ([]*models.PopularPost, error)

	// GetTagStats retrieves statistics for all tags
	GetTagStats(ctx context.Context) ([]*models.TagStats, error)

	// GetCategoryStats retrieves statistics for all categories
	GetCategoryStats(ctx context.Context) ([]*models.CategoryStats, error)

	// GetPostsByDateRange retrieves posts created within a date range
	GetPostsByDateRange(ctx context.Context, startDate, endDate string) ([]*models.Post, error)

	// GetAuthorStats retrieves statistics for posts by author
	GetAuthorStats(ctx context.Context, authorID string) (*models.PostStats, error)
}


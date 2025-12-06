package interfaces

import (
	"context"
	"mongo-db/internal/models"
)

// PostRepository defines the interface for post data operations
// This abstraction allows us to implement it with MongoDB or PostgreSQL
type PostRepository interface {
	// Create creates a new post
	Create(ctx context.Context, post *models.Post) error

	// GetByID retrieves a post by its ID
	GetByID(ctx context.Context, id string) (*models.Post, error)

	// GetBySlug retrieves a post by its slug
	GetBySlug(ctx context.Context, slug string) (*models.Post, error)

	// GetAll retrieves all posts with optional filters
	GetAll(ctx context.Context, filters PostFilters) ([]*models.Post, error)

	// Update updates an existing post
	Update(ctx context.Context, id string, post *models.Post) error

	// Delete deletes a post by ID
	Delete(ctx context.Context, id string) error

	// IncrementViewCount increments the view count for a post
	IncrementViewCount(ctx context.Context, id string) error

	// Search performs a text search on posts
	Search(ctx context.Context, query string) ([]*models.Post, error)

	// GetByAuthor retrieves all posts by a specific author
	GetByAuthor(ctx context.Context, authorID string) ([]*models.Post, error)

	// GetByTag retrieves all posts with a specific tag
	GetByTag(ctx context.Context, tag string) ([]*models.Post, error)

	// GetByCategory retrieves all posts in a specific category
	GetByCategory(ctx context.Context, category string) ([]*models.Post, error)
}

// PostFilters contains optional filters for querying posts
type PostFilters struct {
	Published *bool    // nil = all, true = published only, false = unpublished only
	AuthorID  *string
	Tags      []string
	Categories []string
	Limit     int
	Offset    int
}


package interfaces

import (
	"context"
	"mongo-db/internal/models"
)

// CommentRepository defines the interface for comment data operations
type CommentRepository interface {
	// Create creates a new comment
	Create(ctx context.Context, comment *models.Comment) error

	// GetByID retrieves a comment by its ID
	GetByID(ctx context.Context, id string) (*models.Comment, error)

	// GetByPostID retrieves all comments for a specific post
	GetByPostID(ctx context.Context, postID string) ([]*models.Comment, error)

	// Update updates an existing comment
	Update(ctx context.Context, id string, comment *models.Comment) error

	// Delete deletes a comment by ID
	Delete(ctx context.Context, id string) error

	// CountByPostID returns the number of comments for a post
	CountByPostID(ctx context.Context, postID string) (int, error)
}


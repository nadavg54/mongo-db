package interfaces

import (
	"context"
	"mongo-db/internal/models"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Create creates a new user
	Create(ctx context.Context, user *models.User) error

	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, id string) (*models.User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*models.User, error)

	// GetByUsername retrieves a user by username
	GetByUsername(ctx context.Context, username string) (*models.User, error)

	// Update updates an existing user
	Update(ctx context.Context, id string, user *models.User) error

	// Delete deletes a user by ID
	Delete(ctx context.Context, id string) error

	// GetAll retrieves all users
	GetAll(ctx context.Context) ([]*models.User, error)
}


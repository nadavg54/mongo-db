package services

import (
	"context"
	"errors"
	"fmt"
	"mongo-db/internal/models"
	"mongo-db/internal/repositories/interfaces"
	"strings"
	"time"
)

// UserService handles business logic for users
type UserService struct {
	userRepo interfaces.UserRepository
}

// NewUserService creates a new UserService
func NewUserService(userRepo interfaces.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user with validation
func (s *UserService) CreateUser(ctx context.Context, user *models.User) error {
	if err := s.validateUser(user); err != nil {
		return err
	}

	// Check if username already exists
	existing, err := s.userRepo.GetByUsername(ctx, user.Username)
	if err == nil && existing != nil {
		return fmt.Errorf("username already exists: %w", interfaces.ErrDuplicateKey)
	}
	if err != nil && err != interfaces.ErrNotFound {
		return fmt.Errorf("failed to check username: %w", err)
	}

	// Check if email already exists
	existing, err = s.userRepo.GetByEmail(ctx, user.Email)
	if err == nil && existing != nil {
		return fmt.Errorf("email already exists: %w", interfaces.ErrDuplicateKey)
	}
	if err != nil && err != interfaces.ErrNotFound {
		return fmt.Errorf("failed to check email: %w", err)
	}

	// Set timestamps
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	return s.userRepo.Create(ctx, user)
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(ctx context.Context, id string) (*models.User, error) {
	return s.userRepo.GetByID(ctx, id)
}

// GetUserByEmail retrieves a user by email
func (s *UserService) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	return s.userRepo.GetByEmail(ctx, email)
}

// GetUserByUsername retrieves a user by username
func (s *UserService) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	return s.userRepo.GetByUsername(ctx, username)
}

// UpdateUser updates an existing user with validation
func (s *UserService) UpdateUser(ctx context.Context, id string, user *models.User) error {
	// Verify user exists
	existing, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Validate the updated user
	if err := s.validateUser(user); err != nil {
		return err
	}

	// Check username uniqueness if changed
	if user.Username != existing.Username {
		existingUser, err := s.userRepo.GetByUsername(ctx, user.Username)
		if err == nil && existingUser != nil && existingUser.ID != id {
			return fmt.Errorf("username already exists: %w", interfaces.ErrDuplicateKey)
		}
		if err != nil && err != interfaces.ErrNotFound {
			return fmt.Errorf("failed to check username: %w", err)
		}
	}

	// Check email uniqueness if changed
	if user.Email != existing.Email {
		existingUser, err := s.userRepo.GetByEmail(ctx, user.Email)
		if err == nil && existingUser != nil && existingUser.ID != id {
			return fmt.Errorf("email already exists: %w", interfaces.ErrDuplicateKey)
		}
		if err != nil && err != interfaces.ErrNotFound {
			return fmt.Errorf("failed to check email: %w", err)
		}
	}

	// Preserve some fields
	user.ID = id
	user.CreatedAt = existing.CreatedAt
	user.UpdatedAt = time.Now()

	return s.userRepo.Update(ctx, id, user)
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(ctx context.Context, id string) error {
	// Verify user exists
	_, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	return s.userRepo.Delete(ctx, id)
}

// ListUsers retrieves all users
func (s *UserService) ListUsers(ctx context.Context) ([]*models.User, error) {
	return s.userRepo.GetAll(ctx)
}

// validateUser validates user data
func (s *UserService) validateUser(user *models.User) error {
	if strings.TrimSpace(user.Username) == "" {
		return errors.New("username is required")
	}

	if strings.TrimSpace(user.Email) == "" {
		return errors.New("email is required")
	}

	// Basic email validation
	if !strings.Contains(user.Email, "@") {
		return errors.New("invalid email format")
	}

	return nil
}


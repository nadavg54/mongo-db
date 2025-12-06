package services

import (
	"context"
	"mongo-db/internal/models"
	"mongo-db/internal/repositories/interfaces"
	"strings"
	"testing"
	"time"
)

func TestUserService_CreateUser(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		user    *models.User
		setup   func(*mockUserRepository)
		wantErr bool
		errMsg  string
	}{
		{
			name: "successful creation",
			user: &models.User{
				Username: "testuser",
				Email:    "test@example.com",
				Name:     "Test User",
			},
			setup:   func(*mockUserRepository) {},
			wantErr: false,
		},
		{
			name: "missing username",
			user: &models.User{
				Email: "test@example.com",
				Name:  "Test User",
			},
			setup:   func(*mockUserRepository) {},
			wantErr: true,
			errMsg:  "username is required",
		},
		{
			name: "missing email",
			user: &models.User{
				Username: "testuser",
				Name:     "Test User",
			},
			setup:   func(*mockUserRepository) {},
			wantErr: true,
			errMsg:  "email is required",
		},
		{
			name: "invalid email format",
			user: &models.User{
				Username: "testuser",
				Email:    "invalid-email",
				Name:     "Test User",
			},
			setup:   func(*mockUserRepository) {},
			wantErr: true,
			errMsg:  "invalid email format",
		},
		{
			name: "username already exists",
			user: &models.User{
				Username: "existinguser",
				Email:    "new@example.com",
				Name:     "New User",
			},
			setup: func(userRepo *mockUserRepository) {
				userRepo.users["user-1"] = &models.User{
					ID:       "user-1",
					Username: "existinguser",
					Email:    "existing@example.com",
				}
			},
			wantErr: true,
			errMsg:  "username already exists",
		},
		{
			name: "email already exists",
			user: &models.User{
				Username: "newuser",
				Email:    "existing@example.com",
				Name:     "New User",
			},
			setup: func(userRepo *mockUserRepository) {
				userRepo.users["user-1"] = &models.User{
					ID:       "user-1",
					Username: "existinguser",
					Email:    "existing@example.com",
				}
			},
			wantErr: true,
			errMsg:  "email already exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := newMockUserRepository()
			tt.setup(userRepo)

			service := NewUserService(userRepo)
			err := service.CreateUser(ctx, tt.user)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreateUser() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" {
				if err == nil || !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("CreateUser() error = %v, want error containing %v", err, tt.errMsg)
				}
			}

			if !tt.wantErr {
				if tt.user.ID == "" {
					t.Error("CreateUser() expected user ID to be set")
				}
				if tt.user.CreatedAt.IsZero() {
					t.Error("CreateUser() expected CreatedAt to be set")
				}
			}
		})
	}
}

func TestUserService_GetUser(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepository()

	user := &models.User{
		ID:       "user-1",
		Username: "testuser",
		Email:    "test@example.com",
		Name:     "Test User",
	}
	userRepo.users["user-1"] = user

	service := NewUserService(userRepo)

	t.Run("get existing user", func(t *testing.T) {
		result, err := service.GetUser(ctx, "user-1")
		if err != nil {
			t.Fatalf("GetUser() error = %v", err)
		}
		if result.ID != "user-1" {
			t.Errorf("GetUser() ID = %v, want 'user-1'", result.ID)
		}
	})

	t.Run("user not found", func(t *testing.T) {
		_, err := service.GetUser(ctx, "non-existent")
		if err != interfaces.ErrNotFound {
			t.Errorf("GetUser() error = %v, want ErrNotFound", err)
		}
	})
}

func TestUserService_UpdateUser(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepository()

	// Setup: create a user
	originalUser := &models.User{
		ID:        "user-1",
		Username:  "testuser",
		Email:     "test@example.com",
		Name:      "Test User",
		CreatedAt: time.Now().Add(-24 * time.Hour),
	}
	userRepo.users["user-1"] = originalUser

	service := NewUserService(userRepo)

	t.Run("successful update", func(t *testing.T) {
		updatedUser := &models.User{
			Username: "testuser",
			Email:    "test@example.com",
			Name:     "Updated Name",
		}

		err := service.UpdateUser(ctx, "user-1", updatedUser)
		if err != nil {
			t.Fatalf("UpdateUser() error = %v", err)
		}

		// Verify the user was updated
		user, _ := userRepo.GetByID(ctx, "user-1")
		if user.Name != "Updated Name" {
			t.Errorf("UpdateUser() Name = %v, want 'Updated Name'", user.Name)
		}
		if !user.CreatedAt.Equal(originalUser.CreatedAt) {
			t.Errorf("UpdateUser() expected CreatedAt to be preserved: got %v, want %v", user.CreatedAt, originalUser.CreatedAt)
		}
	})

	t.Run("update with duplicate username", func(t *testing.T) {
		// Create another user
		userRepo.users["user-2"] = &models.User{
			ID:       "user-2",
			Username: "otheruser",
			Email:    "other@example.com",
		}

		updatedUser := &models.User{
			Username: "otheruser", // Try to use existing username
			Email:    "test@example.com",
			Name:     "Test User",
		}

		err := service.UpdateUser(ctx, "user-1", updatedUser)
		if err == nil {
			t.Error("UpdateUser() expected error for duplicate username")
		}
		if !strings.Contains(err.Error(), "username already exists") {
			t.Errorf("UpdateUser() error = %v, want 'username already exists'", err)
		}
	})

	t.Run("user not found", func(t *testing.T) {
		user := &models.User{
			Username: "testuser",
			Email:    "test@example.com",
			Name:     "Test",
		}
		err := service.UpdateUser(ctx, "non-existent", user)
		if err != interfaces.ErrNotFound {
			t.Errorf("UpdateUser() error = %v, want ErrNotFound", err)
		}
	})
}

func TestUserService_DeleteUser(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepository()

	user := &models.User{
		ID:       "user-1",
		Username: "testuser",
		Email:    "test@example.com",
	}
	userRepo.users["user-1"] = user

	service := NewUserService(userRepo)

	err := service.DeleteUser(ctx, "user-1")
	if err != nil {
		t.Fatalf("DeleteUser() error = %v", err)
	}

	// Verify user was deleted
	_, err = userRepo.GetByID(ctx, "user-1")
	if err != interfaces.ErrNotFound {
		t.Error("DeleteUser() expected user to be deleted")
	}
}

func TestUserService_ListUsers(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepository()

	// Setup users
	userRepo.users["user-1"] = &models.User{
		ID:       "user-1",
		Username: "user1",
		Email:    "user1@example.com",
	}
	userRepo.users["user-2"] = &models.User{
		ID:       "user-2",
		Username: "user2",
		Email:    "user2@example.com",
	}

	service := NewUserService(userRepo)

	users, err := service.ListUsers(ctx)
	if err != nil {
		t.Fatalf("ListUsers() error = %v", err)
	}
	if len(users) != 2 {
		t.Errorf("ListUsers() returned %d users, want 2", len(users))
	}
}


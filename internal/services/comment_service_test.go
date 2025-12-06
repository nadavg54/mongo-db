package services

import (
	"context"
	"mongo-db/internal/models"
	"mongo-db/internal/repositories/interfaces"
	"strings"
	"testing"
	"time"
)

// mockCommentRepositoryForService is a mock implementation for CommentService tests
type mockCommentRepositoryForService struct {
	comments map[string]*models.Comment
	createErr error
	getByIDErr error
	updateErr error
	deleteErr error
}

func newMockCommentRepositoryForService() *mockCommentRepositoryForService {
	return &mockCommentRepositoryForService{
		comments: make(map[string]*models.Comment),
	}
}

func (m *mockCommentRepositoryForService) Create(ctx context.Context, comment *models.Comment) error {
	if m.createErr != nil {
		return m.createErr
	}
	if comment.ID == "" {
		comment.ID = "comment-id"
	}
	m.comments[comment.ID] = comment
	return nil
}

func (m *mockCommentRepositoryForService) GetByID(ctx context.Context, id string) (*models.Comment, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}
	comment, exists := m.comments[id]
	if !exists {
		return nil, interfaces.ErrNotFound
	}
	return comment, nil
}

func (m *mockCommentRepositoryForService) GetByPostID(ctx context.Context, postID string) ([]*models.Comment, error) {
	var results []*models.Comment
	for _, comment := range m.comments {
		if comment.PostID == postID {
			results = append(results, comment)
		}
	}
	return results, nil
}

func (m *mockCommentRepositoryForService) Update(ctx context.Context, id string, comment *models.Comment) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	if _, exists := m.comments[id]; !exists {
		return interfaces.ErrNotFound
	}
	comment.ID = id
	m.comments[id] = comment
	return nil
}

func (m *mockCommentRepositoryForService) Delete(ctx context.Context, id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	if _, exists := m.comments[id]; !exists {
		return interfaces.ErrNotFound
	}
	delete(m.comments, id)
	return nil
}

func (m *mockCommentRepositoryForService) CountByPostID(ctx context.Context, postID string) (int, error) {
	count := 0
	for _, comment := range m.comments {
		if comment.PostID == postID {
			count++
		}
	}
	return count, nil
}

func TestCommentService_CreateComment(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		comment *models.Comment
		setup   func(*mockCommentRepositoryForService, *mockPostRepository, *mockUserRepository)
		wantErr bool
		errMsg  string
	}{
		{
			name: "successful creation",
			comment: &models.Comment{
				PostID:   "post-1",
				AuthorID: "user-1",
				Content:  "Great post!",
			},
			setup: func(commentRepo *mockCommentRepositoryForService, postRepo *mockPostRepository, userRepo *mockUserRepository) {
				postRepo.posts["post-1"] = &models.Post{
					ID:        "post-1",
					Title:     "Test Post",
					Published: true,
				}
				userRepo.users["user-1"] = &models.User{
					ID:       "user-1",
					Username: "testuser",
					Name:     "Test User",
					Email:    "test@example.com",
				}
			},
			wantErr: false,
		},
		{
			name: "missing content",
			comment: &models.Comment{
				PostID:   "post-1",
				AuthorID: "user-1",
			},
			setup:   func(*mockCommentRepositoryForService, *mockPostRepository, *mockUserRepository) {},
			wantErr: true,
			errMsg:  "comment content is required",
		},
		{
			name: "missing post ID",
			comment: &models.Comment{
				AuthorID: "user-1",
				Content:  "Great post!",
			},
			setup:   func(*mockCommentRepositoryForService, *mockPostRepository, *mockUserRepository) {},
			wantErr: true,
			errMsg:  "comment post ID is required",
		},
		{
			name: "missing author ID",
			comment: &models.Comment{
				PostID:  "post-1",
				Content: "Great post!",
			},
			setup:   func(*mockCommentRepositoryForService, *mockPostRepository, *mockUserRepository) {},
			wantErr: true,
			errMsg:  "comment author ID is required",
		},
		{
			name: "post not found",
			comment: &models.Comment{
				PostID:   "non-existent",
				AuthorID: "user-1",
				Content:  "Great post!",
			},
			setup:   func(*mockCommentRepositoryForService, *mockPostRepository, *mockUserRepository) {},
			wantErr: true,
			errMsg:  "post not found",
		},
		{
			name: "comment on unpublished post",
			comment: &models.Comment{
				PostID:   "post-1",
				AuthorID: "user-1",
				Content:  "Great post!",
			},
			setup: func(commentRepo *mockCommentRepositoryForService, postRepo *mockPostRepository, userRepo *mockUserRepository) {
				postRepo.posts["post-1"] = &models.Post{
					ID:        "post-1",
					Title:     "Test Post",
					Published: false,
				}
				userRepo.users["user-1"] = &models.User{
					ID:       "user-1",
					Username: "testuser",
				}
			},
			wantErr: true,
			errMsg:  "cannot comment on unpublished post",
		},
		{
			name: "author not found",
			comment: &models.Comment{
				PostID:   "post-1",
				AuthorID: "non-existent",
				Content:  "Great post!",
			},
			setup: func(commentRepo *mockCommentRepositoryForService, postRepo *mockPostRepository, userRepo *mockUserRepository) {
				postRepo.posts["post-1"] = &models.Post{
					ID:        "post-1",
					Title:     "Test Post",
					Published: true,
				}
			},
			wantErr: true,
			errMsg:  "author not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commentRepo := newMockCommentRepositoryForService()
			postRepo := newMockPostRepository()
			userRepo := newMockUserRepository()
			tt.setup(commentRepo, postRepo, userRepo)

			service := NewCommentService(commentRepo, postRepo, userRepo)
			err := service.CreateComment(ctx, tt.comment)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreateComment() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" {
				if err == nil || !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("CreateComment() error = %v, want error containing %v", err, tt.errMsg)
				}
			}

			if !tt.wantErr {
				if tt.comment.ID == "" {
					t.Error("CreateComment() expected comment ID to be set")
				}
				if tt.comment.CreatedAt.IsZero() {
					t.Error("CreateComment() expected CreatedAt to be set")
				}
				if tt.comment.AuthorName == "" {
					t.Error("CreateComment() expected AuthorName to be denormalized")
				}
			}
		})
	}
}

func TestCommentService_GetComment(t *testing.T) {
	ctx := context.Background()
	commentRepo := newMockCommentRepositoryForService()
	postRepo := newMockPostRepository()
	userRepo := newMockUserRepository()

	comment := &models.Comment{
		ID:        "comment-1",
		PostID:    "post-1",
		AuthorID:  "user-1",
		Content:   "Test comment",
		CreatedAt: time.Now(),
	}
	commentRepo.comments["comment-1"] = comment

	service := NewCommentService(commentRepo, postRepo, userRepo)

	t.Run("get existing comment", func(t *testing.T) {
		result, err := service.GetComment(ctx, "comment-1")
		if err != nil {
			t.Fatalf("GetComment() error = %v", err)
		}
		if result.ID != "comment-1" {
			t.Errorf("GetComment() ID = %v, want 'comment-1'", result.ID)
		}
	})

	t.Run("comment not found", func(t *testing.T) {
		_, err := service.GetComment(ctx, "non-existent")
		if err != interfaces.ErrNotFound {
			t.Errorf("GetComment() error = %v, want ErrNotFound", err)
		}
	})
}

func TestCommentService_GetCommentsByPost(t *testing.T) {
	ctx := context.Background()
	commentRepo := newMockCommentRepositoryForService()
	postRepo := newMockPostRepository()
	userRepo := newMockUserRepository()

	// Setup: create post and comments
	postRepo.posts["post-1"] = &models.Post{
		ID:        "post-1",
		Title:     "Test Post",
		Published: true,
	}

	commentRepo.comments["comment-1"] = &models.Comment{
		ID:      "comment-1",
		PostID:  "post-1",
		Content: "First comment",
	}
	commentRepo.comments["comment-2"] = &models.Comment{
		ID:      "comment-2",
		PostID:  "post-1",
		Content: "Second comment",
	}
	commentRepo.comments["comment-3"] = &models.Comment{
		ID:      "comment-3",
		PostID:  "post-2",
		Content: "Comment on different post",
	}

	service := NewCommentService(commentRepo, postRepo, userRepo)

	t.Run("get comments for post", func(t *testing.T) {
		results, err := service.GetCommentsByPost(ctx, "post-1")
		if err != nil {
			t.Fatalf("GetCommentsByPost() error = %v", err)
		}
		if len(results) != 2 {
			t.Errorf("GetCommentsByPost() returned %d results, want 2", len(results))
		}
	})

	t.Run("post not found", func(t *testing.T) {
		_, err := service.GetCommentsByPost(ctx, "non-existent")
		if err != interfaces.ErrNotFound {
			t.Errorf("GetCommentsByPost() error = %v, want ErrNotFound", err)
		}
	})
}

func TestCommentService_UpdateComment(t *testing.T) {
	ctx := context.Background()
	commentRepo := newMockCommentRepositoryForService()
	postRepo := newMockPostRepository()
	userRepo := newMockUserRepository()

	// Setup: create a comment
	originalComment := &models.Comment{
		ID:         "comment-1",
		PostID:     "post-1",
		AuthorID:   "user-1",
		AuthorName: "Test User",
		Content:    "Original content",
		CreatedAt:  time.Now().Add(-24 * time.Hour),
	}
	commentRepo.comments["comment-1"] = originalComment

	service := NewCommentService(commentRepo, postRepo, userRepo)

	t.Run("successful update", func(t *testing.T) {
		updatedComment := &models.Comment{
			PostID:  "post-1",
			AuthorID: "user-1",
			Content: "Updated content",
		}

		err := service.UpdateComment(ctx, "comment-1", updatedComment)
		if err != nil {
			t.Fatalf("UpdateComment() error = %v", err)
		}

		// Verify the comment was updated
		comment, _ := commentRepo.GetByID(ctx, "comment-1")
		if comment.Content != "Updated content" {
			t.Errorf("UpdateComment() Content = %v, want 'Updated content'", comment.Content)
		}
		if comment.PostID != "post-1" {
			t.Errorf("UpdateComment() PostID = %v, want 'post-1' (preserved)", comment.PostID)
		}
		if comment.AuthorID != "user-1" {
			t.Errorf("UpdateComment() AuthorID = %v, want 'user-1' (preserved)", comment.AuthorID)
		}
	})

	t.Run("comment not found", func(t *testing.T) {
		comment := &models.Comment{
			Content: "Test",
		}
		err := service.UpdateComment(ctx, "non-existent", comment)
		if err != interfaces.ErrNotFound {
			t.Errorf("UpdateComment() error = %v, want ErrNotFound", err)
		}
	})
}

func TestCommentService_DeleteComment(t *testing.T) {
	ctx := context.Background()
	commentRepo := newMockCommentRepositoryForService()
	postRepo := newMockPostRepository()
	userRepo := newMockUserRepository()

	comment := &models.Comment{
		ID:      "comment-1",
		PostID:  "post-1",
		Content: "Test comment",
	}
	commentRepo.comments["comment-1"] = comment

	service := NewCommentService(commentRepo, postRepo, userRepo)

	err := service.DeleteComment(ctx, "comment-1")
	if err != nil {
		t.Fatalf("DeleteComment() error = %v", err)
	}

	// Verify comment was deleted
	_, err = commentRepo.GetByID(ctx, "comment-1")
	if err != interfaces.ErrNotFound {
		t.Error("DeleteComment() expected comment to be deleted")
	}
}

func TestCommentService_GetCommentCount(t *testing.T) {
	ctx := context.Background()
	commentRepo := newMockCommentRepositoryForService()
	postRepo := newMockPostRepository()
	userRepo := newMockUserRepository()

	// Setup comments
	commentRepo.comments["comment-1"] = &models.Comment{
		ID:     "comment-1",
		PostID: "post-1",
	}
	commentRepo.comments["comment-2"] = &models.Comment{
		ID:     "comment-2",
		PostID: "post-1",
	}
	commentRepo.comments["comment-3"] = &models.Comment{
		ID:     "comment-3",
		PostID: "post-2",
	}

	service := NewCommentService(commentRepo, postRepo, userRepo)

	count, err := service.GetCommentCount(ctx, "post-1")
	if err != nil {
		t.Fatalf("GetCommentCount() error = %v", err)
	}
	if count != 2 {
		t.Errorf("GetCommentCount() = %v, want 2", count)
	}
}


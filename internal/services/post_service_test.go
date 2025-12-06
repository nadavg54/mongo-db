package services

import (
	"context"
	"mongo-db/internal/models"
	"mongo-db/internal/repositories/interfaces"
	"strings"
	"testing"
	"time"
)

// mockPostRepository is a mock implementation of PostRepository
type mockPostRepository struct {
	posts        map[string]*models.Post
	createErr    error
	getByIDErr   error
	updateErr    error
	deleteErr    error
	incrementErr error
}

func newMockPostRepository() *mockPostRepository {
	return &mockPostRepository{
		posts: make(map[string]*models.Post),
	}
}

func (m *mockPostRepository) Create(ctx context.Context, post *models.Post) error {
	if m.createErr != nil {
		return m.createErr
	}
	if post.ID == "" {
		post.ID = "generated-id"
	}
	m.posts[post.ID] = post
	return nil
}

func (m *mockPostRepository) GetByID(ctx context.Context, id string) (*models.Post, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}
	post, exists := m.posts[id]
	if !exists {
		return nil, interfaces.ErrNotFound
	}
	return post, nil
}

func (m *mockPostRepository) GetBySlug(ctx context.Context, slug string) (*models.Post, error) {
	for _, post := range m.posts {
		if post.Slug == slug {
			return post, nil
		}
	}
	return nil, interfaces.ErrNotFound
}

func (m *mockPostRepository) GetAll(ctx context.Context, filters interfaces.PostFilters) ([]*models.Post, error) {
	var results []*models.Post
	for _, post := range m.posts {
		if filters.Published != nil && post.Published != *filters.Published {
			continue
		}
		if filters.AuthorID != nil && post.AuthorID != *filters.AuthorID {
			continue
		}
		results = append(results, post)
	}
	return results, nil
}

func (m *mockPostRepository) Update(ctx context.Context, id string, post *models.Post) error {
	if m.updateErr != nil {
		return m.updateErr
	}
	if _, exists := m.posts[id]; !exists {
		return interfaces.ErrNotFound
	}
	post.ID = id
	m.posts[id] = post
	return nil
}

func (m *mockPostRepository) Delete(ctx context.Context, id string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	if _, exists := m.posts[id]; !exists {
		return interfaces.ErrNotFound
	}
	delete(m.posts, id)
	return nil
}

func (m *mockPostRepository) IncrementViewCount(ctx context.Context, id string) error {
	if m.incrementErr != nil {
		return m.incrementErr
	}
	post, exists := m.posts[id]
	if !exists {
		return interfaces.ErrNotFound
	}
	post.ViewCount++
	return nil
}

func (m *mockPostRepository) Search(ctx context.Context, query string) ([]*models.Post, error) {
	var results []*models.Post
	query = strings.ToLower(query)
	for _, post := range m.posts {
		if strings.Contains(strings.ToLower(post.Title), query) ||
			strings.Contains(strings.ToLower(post.Content), query) {
			results = append(results, post)
		}
	}
	return results, nil
}

func (m *mockPostRepository) GetByAuthor(ctx context.Context, authorID string) ([]*models.Post, error) {
	var results []*models.Post
	for _, post := range m.posts {
		if post.AuthorID == authorID {
			results = append(results, post)
		}
	}
	return results, nil
}

func (m *mockPostRepository) GetByTag(ctx context.Context, tag string) ([]*models.Post, error) {
	var results []*models.Post
	for _, post := range m.posts {
		for _, postTag := range post.Tags {
			if postTag == tag {
				results = append(results, post)
				break
			}
		}
	}
	return results, nil
}

func (m *mockPostRepository) GetByCategory(ctx context.Context, category string) ([]*models.Post, error) {
	var results []*models.Post
	for _, post := range m.posts {
		for _, postCategory := range post.Categories {
			if postCategory == category {
				results = append(results, post)
				break
			}
		}
	}
	return results, nil
}

// mockUserRepository is a mock implementation of UserRepository
type mockUserRepository struct {
	users map[string]*models.User
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users: make(map[string]*models.User),
	}
}

func (m *mockUserRepository) Create(ctx context.Context, user *models.User) error {
	if user.ID == "" {
		user.ID = "user-id"
	}
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, interfaces.ErrNotFound
	}
	return user, nil
}

func (m *mockUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, interfaces.ErrNotFound
}

func (m *mockUserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	for _, user := range m.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, interfaces.ErrNotFound
}

func (m *mockUserRepository) Update(ctx context.Context, id string, user *models.User) error {
	if _, exists := m.users[id]; !exists {
		return interfaces.ErrNotFound
	}
	user.ID = id
	m.users[id] = user
	return nil
}

func (m *mockUserRepository) Delete(ctx context.Context, id string) error {
	if _, exists := m.users[id]; !exists {
		return interfaces.ErrNotFound
	}
	delete(m.users, id)
	return nil
}

func (m *mockUserRepository) GetAll(ctx context.Context) ([]*models.User, error) {
	var results []*models.User
	for _, user := range m.users {
		results = append(results, user)
	}
	return results, nil
}

// mockCommentRepository is a minimal mock for CommentRepository
type mockCommentRepository struct{}

func newMockCommentRepository() *mockCommentRepository {
	return &mockCommentRepository{}
}

func (m *mockCommentRepository) Create(ctx context.Context, comment *models.Comment) error {
	return nil
}

func (m *mockCommentRepository) GetByID(ctx context.Context, id string) (*models.Comment, error) {
	return nil, interfaces.ErrNotFound
}

func (m *mockCommentRepository) GetByPostID(ctx context.Context, postID string) ([]*models.Comment, error) {
	return nil, nil
}

func (m *mockCommentRepository) Update(ctx context.Context, id string, comment *models.Comment) error {
	return nil
}

func (m *mockCommentRepository) Delete(ctx context.Context, id string) error {
	return nil
}

func (m *mockCommentRepository) CountByPostID(ctx context.Context, postID string) (int, error) {
	return 0, nil
}

func TestPostService_CreatePost(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		post    *models.Post
		setup   func(*mockPostRepository, *mockUserRepository)
		wantErr bool
		errMsg  string
	}{
		{
			name: "successful creation",
			post: &models.Post{
				Title:    "Test Post",
				Content:  "Test Content",
				AuthorID: "author-1",
			},
			setup: func(postRepo *mockPostRepository, userRepo *mockUserRepository) {
				userRepo.users["author-1"] = &models.User{
					ID:       "author-1",
					Username: "testuser",
					Email:    "test@example.com",
				}
			},
			wantErr: false,
		},
		{
			name: "missing title",
			post: &models.Post{
				Content:  "Test Content",
				AuthorID: "author-1",
			},
			setup:   func(*mockPostRepository, *mockUserRepository) {},
			wantErr: true,
			errMsg:  "post title is required",
		},
		{
			name: "missing content",
			post: &models.Post{
				Title:    "Test Post",
				AuthorID: "author-1",
			},
			setup:   func(*mockPostRepository, *mockUserRepository) {},
			wantErr: true,
			errMsg:  "post content is required",
		},
		{
			name: "missing author ID",
			post: &models.Post{
				Title:   "Test Post",
				Content: "Test Content",
			},
			setup:   func(*mockPostRepository, *mockUserRepository) {},
			wantErr: true,
			errMsg:  "post author ID is required",
		},
		{
			name: "author not found",
			post: &models.Post{
				Title:    "Test Post",
				Content:  "Test Content",
				AuthorID: "non-existent",
			},
			setup:   func(*mockPostRepository, *mockUserRepository) {},
			wantErr: true,
			errMsg:  "author not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			postRepo := newMockPostRepository()
			userRepo := newMockUserRepository()
			commentRepo := newMockCommentRepository()
			tt.setup(postRepo, userRepo)

			service := NewPostService(postRepo, userRepo, commentRepo)
			err := service.CreatePost(ctx, tt.post)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreatePost() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" {
				if err == nil || !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("CreatePost() error = %v, want error containing %v", err, tt.errMsg)
				}
			}

			if !tt.wantErr {
				if tt.post.ID == "" {
					t.Error("CreatePost() expected post ID to be set")
				}
				if tt.post.CreatedAt.IsZero() {
					t.Error("CreatePost() expected CreatedAt to be set")
				}
				if tt.post.Slug == "" {
					t.Error("CreatePost() expected slug to be generated")
				}
			}
		})
	}
}

func TestPostService_GetPost(t *testing.T) {
	ctx := context.Background()

	t.Run("get post without incrementing views", func(t *testing.T) {
		postRepo := newMockPostRepository()
		userRepo := newMockUserRepository()
		commentRepo := newMockCommentRepository()

		post := &models.Post{
			ID:        "post-1",
			Title:     "Test Post",
			Content:   "Test Content",
			AuthorID:  "author-1",
			Published: true,
			ViewCount: 5,
		}
		postRepo.posts["post-1"] = post

		service := NewPostService(postRepo, userRepo, commentRepo)
		result, err := service.GetPost(ctx, "post-1", false)
		if err != nil {
			t.Fatalf("GetPost() error = %v", err)
		}
		if result.ViewCount != 5 {
			t.Errorf("GetPost() ViewCount = %v, want 5", result.ViewCount)
		}
	})

	t.Run("get post and increment views", func(t *testing.T) {
		postRepo := newMockPostRepository()
		userRepo := newMockUserRepository()
		commentRepo := newMockCommentRepository()

		post := &models.Post{
			ID:        "post-1",
			Title:     "Test Post",
			Content:   "Test Content",
			AuthorID:  "author-1",
			Published: true,
			ViewCount: 5,
		}
		postRepo.posts["post-1"] = post

		service := NewPostService(postRepo, userRepo, commentRepo)
		result, err := service.GetPost(ctx, "post-1", true)
		if err != nil {
			t.Fatalf("GetPost() error = %v", err)
		}
		if result.ViewCount != 6 {
			t.Errorf("GetPost() ViewCount = %v, want 6", result.ViewCount)
		}
	})

	t.Run("post not found", func(t *testing.T) {
		postRepo := newMockPostRepository()
		userRepo := newMockUserRepository()
		commentRepo := newMockCommentRepository()

		service := NewPostService(postRepo, userRepo, commentRepo)
		_, err := service.GetPost(ctx, "non-existent", false)
		if err != interfaces.ErrNotFound {
			t.Errorf("GetPost() error = %v, want ErrNotFound", err)
		}
	})
}

func TestPostService_UpdatePost(t *testing.T) {
	ctx := context.Background()
	postRepo := newMockPostRepository()
	userRepo := newMockUserRepository()
	commentRepo := newMockCommentRepository()

	// Setup: create a post
	originalPost := &models.Post{
		ID:        "post-1",
		Title:     "Original Title",
		Content:   "Original Content",
		AuthorID:  "author-1",
		Slug:      "original-title",
		ViewCount: 10,
		CreatedAt: time.Now().Add(-24 * time.Hour),
	}
	postRepo.posts["post-1"] = originalPost

	service := NewPostService(postRepo, userRepo, commentRepo)

	t.Run("successful update", func(t *testing.T) {
		updatedPost := &models.Post{
			Title:    "Updated Title",
			Content:  "Updated Content",
			AuthorID: "author-1",
		}

		err := service.UpdatePost(ctx, "post-1", updatedPost)
		if err != nil {
			t.Fatalf("UpdatePost() error = %v", err)
		}

		// Verify the post was updated
		post, _ := postRepo.GetByID(ctx, "post-1")
		if post.Title != "Updated Title" {
			t.Errorf("UpdatePost() Title = %v, want 'Updated Title'", post.Title)
		}
		if post.ViewCount != 10 {
			t.Errorf("UpdatePost() ViewCount = %v, want 10 (preserved)", post.ViewCount)
		}
		if post.Slug == "original-title" {
			t.Error("UpdatePost() expected slug to be regenerated when title changes")
		}
	})

	t.Run("post not found", func(t *testing.T) {
		post := &models.Post{
			Title:    "Test",
			Content:  "Test",
			AuthorID: "author-1",
		}
		err := service.UpdatePost(ctx, "non-existent", post)
		if err != interfaces.ErrNotFound {
			t.Errorf("UpdatePost() error = %v, want ErrNotFound", err)
		}
	})
}

func TestPostService_PublishPost(t *testing.T) {
	ctx := context.Background()
	postRepo := newMockPostRepository()
	userRepo := newMockUserRepository()
	commentRepo := newMockCommentRepository()

	service := NewPostService(postRepo, userRepo, commentRepo)

	t.Run("publish unpublished post", func(t *testing.T) {
		post := &models.Post{
			ID:        "post-1",
			Title:     "Test Post",
			Content:   "Test Content",
			Published: false,
		}
		postRepo.posts["post-1"] = post

		err := service.PublishPost(ctx, "post-1")
		if err != nil {
			t.Fatalf("PublishPost() error = %v", err)
		}

		updated, _ := postRepo.GetByID(ctx, "post-1")
		if !updated.Published {
			t.Error("PublishPost() expected Published to be true")
		}
	})

	t.Run("publish already published post", func(t *testing.T) {
		post := &models.Post{
			ID:        "post-2",
			Title:     "Test Post",
			Content:   "Test Content",
			Published: true,
		}
		postRepo.posts["post-2"] = post

		err := service.PublishPost(ctx, "post-2")
		if err == nil {
			t.Error("PublishPost() expected error for already published post")
		}
	})
}

func TestPostService_DeletePost(t *testing.T) {
	ctx := context.Background()
	postRepo := newMockPostRepository()
	userRepo := newMockUserRepository()
	commentRepo := newMockCommentRepository()

	post := &models.Post{
		ID:      "post-1",
		Title:   "Test Post",
		Content: "Test Content",
	}
	postRepo.posts["post-1"] = post

	service := NewPostService(postRepo, userRepo, commentRepo)

	err := service.DeletePost(ctx, "post-1")
	if err != nil {
		t.Fatalf("DeletePost() error = %v", err)
	}

	// Verify post was deleted
	_, err = postRepo.GetByID(ctx, "post-1")
	if err != interfaces.ErrNotFound {
		t.Error("DeletePost() expected post to be deleted")
	}
}

func TestPostService_SearchPosts(t *testing.T) {
	ctx := context.Background()
	postRepo := newMockPostRepository()
	userRepo := newMockUserRepository()
	commentRepo := newMockCommentRepository()

	// Setup posts
	postRepo.posts["post-1"] = &models.Post{
		ID:      "post-1",
		Title:   "Go Programming",
		Content: "Learn Go",
	}
	postRepo.posts["post-2"] = &models.Post{
		ID:      "post-2",
		Title:   "Python Basics",
		Content: "Learn Python",
	}

	service := NewPostService(postRepo, userRepo, commentRepo)

	t.Run("search finds matching posts", func(t *testing.T) {
		results, err := service.SearchPosts(ctx, "Go")
		if err != nil {
			t.Fatalf("SearchPosts() error = %v", err)
		}
		if len(results) != 1 {
			t.Errorf("SearchPosts() returned %d results, want 1", len(results))
		}
	})

	t.Run("empty query returns empty results", func(t *testing.T) {
		results, err := service.SearchPosts(ctx, "   ")
		if err != nil {
			t.Fatalf("SearchPosts() error = %v", err)
		}
		if len(results) != 0 {
			t.Errorf("SearchPosts() returned %d results, want 0", len(results))
		}
	})
}

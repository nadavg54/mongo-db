package services

import (
	"context"
	"mongo-db/internal/models"
	"mongo-db/internal/repositories/interfaces"
	"testing"
)

// mockAnalyticsRepository is a mock implementation of AnalyticsRepository
type mockAnalyticsRepository struct {
	postStats        map[string]*models.PostStats
	popularPosts     []*models.PopularPost
	tagStats         []*models.TagStats
	categoryStats    []*models.CategoryStats
	postsByDateRange []*models.Post
	authorStats      map[string]*models.PostStats
	getPostStatsErr  error
}

func newMockAnalyticsRepository() *mockAnalyticsRepository {
	return &mockAnalyticsRepository{
		postStats:   make(map[string]*models.PostStats),
		popularPosts: []*models.PopularPost{},
		tagStats:     []*models.TagStats{},
		categoryStats: []*models.CategoryStats{},
		postsByDateRange: []*models.Post{},
		authorStats: make(map[string]*models.PostStats),
	}
}

func (m *mockAnalyticsRepository) GetPostStats(ctx context.Context, postID string) (*models.PostStats, error) {
	if m.getPostStatsErr != nil {
		return nil, m.getPostStatsErr
	}
	stats, exists := m.postStats[postID]
	if !exists {
		return &models.PostStats{
			PostID:       postID,
			ViewCount:    0,
			CommentCount: 0,
		}, nil
	}
	return stats, nil
}

func (m *mockAnalyticsRepository) GetPopularPosts(ctx context.Context, limit int) ([]*models.PopularPost, error) {
	if limit > len(m.popularPosts) {
		limit = len(m.popularPosts)
	}
	return m.popularPosts[:limit], nil
}

func (m *mockAnalyticsRepository) GetTagStats(ctx context.Context) ([]*models.TagStats, error) {
	return m.tagStats, nil
}

func (m *mockAnalyticsRepository) GetCategoryStats(ctx context.Context) ([]*models.CategoryStats, error) {
	return m.categoryStats, nil
}

func (m *mockAnalyticsRepository) GetPostsByDateRange(ctx context.Context, startDate, endDate string) ([]*models.Post, error) {
	return m.postsByDateRange, nil
}

func (m *mockAnalyticsRepository) GetAuthorStats(ctx context.Context, authorID string) (*models.PostStats, error) {
	stats, exists := m.authorStats[authorID]
	if !exists {
		return &models.PostStats{
			PostID:       authorID,
			ViewCount:    0,
			CommentCount: 0,
		}, nil
	}
	return stats, nil
}

func TestAnalyticsService_GetPostStats(t *testing.T) {
	ctx := context.Background()
	analyticsRepo := newMockAnalyticsRepository()
	postRepo := newMockPostRepository()

	// Setup: create a post
	postRepo.posts["post-1"] = &models.Post{
		ID:      "post-1",
		Title:   "Test Post",
		Content: "Test Content",
	}

	analyticsRepo.postStats["post-1"] = &models.PostStats{
		PostID:       "post-1",
		ViewCount:    100,
		CommentCount: 25,
	}

	service := NewAnalyticsService(analyticsRepo, postRepo)

	t.Run("get stats for existing post", func(t *testing.T) {
		stats, err := service.GetPostStats(ctx, "post-1")
		if err != nil {
			t.Fatalf("GetPostStats() error = %v", err)
		}
		if stats.ViewCount != 100 {
			t.Errorf("GetPostStats() ViewCount = %v, want 100", stats.ViewCount)
		}
		if stats.CommentCount != 25 {
			t.Errorf("GetPostStats() CommentCount = %v, want 25", stats.CommentCount)
		}
	})

	t.Run("post not found", func(t *testing.T) {
		_, err := service.GetPostStats(ctx, "non-existent")
		if err != interfaces.ErrNotFound {
			t.Errorf("GetPostStats() error = %v, want ErrNotFound", err)
		}
	})
}

func TestAnalyticsService_GetPopularPosts(t *testing.T) {
	ctx := context.Background()
	analyticsRepo := newMockAnalyticsRepository()
	postRepo := newMockPostRepository()

	analyticsRepo.popularPosts = []*models.PopularPost{
		{
			PostID:       "post-1",
			Title:        "Most Popular",
			ViewCount:    1000,
			CommentCount: 100,
		},
		{
			PostID:       "post-2",
			Title:        "Second Popular",
			ViewCount:    500,
			CommentCount: 50,
		},
		{
			PostID:       "post-3",
			Title:        "Third Popular",
			ViewCount:    250,
			CommentCount: 25,
		},
	}

	service := NewAnalyticsService(analyticsRepo, postRepo)

	t.Run("get popular posts with limit", func(t *testing.T) {
		results, err := service.GetPopularPosts(ctx, 2)
		if err != nil {
			t.Fatalf("GetPopularPosts() error = %v", err)
		}
		if len(results) != 2 {
			t.Errorf("GetPopularPosts() returned %d results, want 2", len(results))
		}
		if results[0].PostID != "post-1" {
			t.Errorf("GetPopularPosts() first result PostID = %v, want 'post-1'", results[0].PostID)
		}
	})

	t.Run("get popular posts with default limit", func(t *testing.T) {
		results, err := service.GetPopularPosts(ctx, 0)
		if err != nil {
			t.Fatalf("GetPopularPosts() error = %v", err)
		}
		if len(results) != 3 {
			t.Errorf("GetPopularPosts() returned %d results, want 3", len(results))
		}
	})
}

func TestAnalyticsService_GetTagStats(t *testing.T) {
	ctx := context.Background()
	analyticsRepo := newMockAnalyticsRepository()
	postRepo := newMockPostRepository()

	analyticsRepo.tagStats = []*models.TagStats{
		{Tag: "go", Count: 10},
		{Tag: "python", Count: 5},
		{Tag: "javascript", Count: 3},
	}

	service := NewAnalyticsService(analyticsRepo, postRepo)

	results, err := service.GetTagStats(ctx)
	if err != nil {
		t.Fatalf("GetTagStats() error = %v", err)
	}
	if len(results) != 3 {
		t.Errorf("GetTagStats() returned %d results, want 3", len(results))
	}
	if results[0].Tag != "go" {
		t.Errorf("GetTagStats() first result Tag = %v, want 'go'", results[0].Tag)
	}
}

func TestAnalyticsService_GetCategoryStats(t *testing.T) {
	ctx := context.Background()
	analyticsRepo := newMockAnalyticsRepository()
	postRepo := newMockPostRepository()

	analyticsRepo.categoryStats = []*models.CategoryStats{
		{Category: "tutorial", Count: 15},
		{Category: "news", Count: 8},
	}

	service := NewAnalyticsService(analyticsRepo, postRepo)

	results, err := service.GetCategoryStats(ctx)
	if err != nil {
		t.Fatalf("GetCategoryStats() error = %v", err)
	}
	if len(results) != 2 {
		t.Errorf("GetCategoryStats() returned %d results, want 2", len(results))
	}
}

func TestAnalyticsService_GetAuthorStats(t *testing.T) {
	ctx := context.Background()
	analyticsRepo := newMockAnalyticsRepository()
	postRepo := newMockPostRepository()

	analyticsRepo.authorStats["author-1"] = &models.PostStats{
		PostID:       "author-1",
		ViewCount:    5000,
		CommentCount: 200,
	}

	service := NewAnalyticsService(analyticsRepo, postRepo)

	stats, err := service.GetAuthorStats(ctx, "author-1")
	if err != nil {
		t.Fatalf("GetAuthorStats() error = %v", err)
	}
	if stats.ViewCount != 5000 {
		t.Errorf("GetAuthorStats() ViewCount = %v, want 5000", stats.ViewCount)
	}
	if stats.CommentCount != 200 {
		t.Errorf("GetAuthorStats() CommentCount = %v, want 200", stats.CommentCount)
	}
}


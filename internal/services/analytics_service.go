package services

import (
	"context"
	"mongo-db/internal/models"
	"mongo-db/internal/repositories/interfaces"
)

// AnalyticsService handles business logic for analytics
type AnalyticsService struct {
	analyticsRepo interfaces.AnalyticsRepository
	postRepo      interfaces.PostRepository
}

// NewAnalyticsService creates a new AnalyticsService
func NewAnalyticsService(
	analyticsRepo interfaces.AnalyticsRepository,
	postRepo interfaces.PostRepository,
) *AnalyticsService {
	return &AnalyticsService{
		analyticsRepo: analyticsRepo,
		postRepo:      postRepo,
	}
}

// GetPostStats retrieves statistics for a specific post
func (s *AnalyticsService) GetPostStats(ctx context.Context, postID string) (*models.PostStats, error) {
	// Verify post exists
	_, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, err
	}

	return s.analyticsRepo.GetPostStats(ctx, postID)
}

// GetPopularPosts retrieves the most popular posts
func (s *AnalyticsService) GetPopularPosts(ctx context.Context, limit int) ([]*models.PopularPost, error) {
	if limit <= 0 {
		limit = 10 // Default limit
	}
	return s.analyticsRepo.GetPopularPosts(ctx, limit)
}

// GetTagStats retrieves statistics for all tags
func (s *AnalyticsService) GetTagStats(ctx context.Context) ([]*models.TagStats, error) {
	return s.analyticsRepo.GetTagStats(ctx)
}

// GetCategoryStats retrieves statistics for all categories
func (s *AnalyticsService) GetCategoryStats(ctx context.Context) ([]*models.CategoryStats, error) {
	return s.analyticsRepo.GetCategoryStats(ctx)
}

// GetPostsByDateRange retrieves posts created within a date range
func (s *AnalyticsService) GetPostsByDateRange(ctx context.Context, startDate, endDate string) ([]*models.Post, error) {
	return s.analyticsRepo.GetPostsByDateRange(ctx, startDate, endDate)
}

// GetAuthorStats retrieves statistics for posts by author
func (s *AnalyticsService) GetAuthorStats(ctx context.Context, authorID string) (*models.PostStats, error) {
	return s.analyticsRepo.GetAuthorStats(ctx, authorID)
}


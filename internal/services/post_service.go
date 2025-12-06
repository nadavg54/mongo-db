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

// PostService handles business logic for blog posts
type PostService struct {
	postRepo    interfaces.PostRepository
	userRepo    interfaces.UserRepository
	commentRepo interfaces.CommentRepository
}

// NewPostService creates a new PostService
func NewPostService(
	postRepo interfaces.PostRepository,
	userRepo interfaces.UserRepository,
	commentRepo interfaces.CommentRepository,
) *PostService {
	return &PostService{
		postRepo:    postRepo,
		userRepo:    userRepo,
		commentRepo: commentRepo,
	}
}

// CreatePost creates a new blog post with validation
func (s *PostService) CreatePost(ctx context.Context, post *models.Post) error {
	if err := s.validatePost(post); err != nil {
		return err
	}

	// Verify author exists
	_, err := s.userRepo.GetByID(ctx, post.AuthorID)
	if err != nil {
		if err == interfaces.ErrNotFound {
			return fmt.Errorf("author not found: %w", err)
		}
		return fmt.Errorf("failed to verify author: %w", err)
	}

	// Generate slug if not provided
	if post.Slug == "" {
		post.Slug = s.generateSlug(post.Title)
	}

	// Set timestamps
	now := time.Now()
	post.CreatedAt = now
	post.UpdatedAt = now
	post.ViewCount = 0

	// Create the post
	return s.postRepo.Create(ctx, post)
}

// GetPost retrieves a post by ID and increments view count if published
func (s *PostService) GetPost(ctx context.Context, id string, incrementViews bool) (*models.Post, error) {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Increment view count if requested and post is published
	if incrementViews && post.Published {
		if err := s.postRepo.IncrementViewCount(ctx, id); err != nil {
			// Log error but don't fail the request
			// In production, you'd use a logger here
		} else {
			// Reload the post to get the updated view count
			post, err = s.postRepo.GetByID(ctx, id)
			if err != nil {
				return nil, err
			}
		}
	}

	return post, nil
}

// GetPostBySlug retrieves a post by slug
func (s *PostService) GetPostBySlug(ctx context.Context, slug string, incrementViews bool) (*models.Post, error) {
	post, err := s.postRepo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	if incrementViews && post.Published {
		if err := s.postRepo.IncrementViewCount(ctx, post.ID); err != nil {
			// Log error but don't fail the request
		} else {
			// Reload the post to get the updated view count
			post, err = s.postRepo.GetByID(ctx, post.ID)
			if err != nil {
				return nil, err
			}
		}
	}

	return post, nil
}

// UpdatePost updates an existing post with validation
func (s *PostService) UpdatePost(ctx context.Context, id string, post *models.Post) error {
	// Verify post exists
	existing, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Validate the updated post
	if err := s.validatePost(post); err != nil {
		return err
	}

	// Preserve some fields
	post.ID = id
	post.CreatedAt = existing.CreatedAt
	post.UpdatedAt = time.Now()
	post.ViewCount = existing.ViewCount

	// Regenerate slug if title changed
	if post.Title != existing.Title && post.Slug == existing.Slug {
		post.Slug = s.generateSlug(post.Title)
	}

	return s.postRepo.Update(ctx, id, post)
}

// PublishPost publishes a post
func (s *PostService) PublishPost(ctx context.Context, id string) error {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if post.Published {
		return errors.New("post is already published")
	}

	post.Published = true
	post.UpdatedAt = time.Now()

	return s.postRepo.Update(ctx, id, post)
}

// UnpublishPost unpublishes a post
func (s *PostService) UnpublishPost(ctx context.Context, id string) error {
	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if !post.Published {
		return errors.New("post is already unpublished")
	}

	post.Published = false
	post.UpdatedAt = time.Now()

	return s.postRepo.Update(ctx, id, post)
}

// DeletePost deletes a post
func (s *PostService) DeletePost(ctx context.Context, id string) error {
	// Verify post exists
	_, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	return s.postRepo.Delete(ctx, id)
}

// ListPosts retrieves posts with filters
func (s *PostService) ListPosts(ctx context.Context, filters interfaces.PostFilters) ([]*models.Post, error) {
	return s.postRepo.GetAll(ctx, filters)
}

// SearchPosts performs a text search on posts
func (s *PostService) SearchPosts(ctx context.Context, query string) ([]*models.Post, error) {
	if strings.TrimSpace(query) == "" {
		return []*models.Post{}, nil
	}

	return s.postRepo.Search(ctx, query)
}

// GetPostsByAuthor retrieves all posts by a specific author
func (s *PostService) GetPostsByAuthor(ctx context.Context, authorID string) ([]*models.Post, error) {
	return s.postRepo.GetByAuthor(ctx, authorID)
}

// GetPostsByTag retrieves all posts with a specific tag
func (s *PostService) GetPostsByTag(ctx context.Context, tag string) ([]*models.Post, error) {
	return s.postRepo.GetByTag(ctx, tag)
}

// GetPostsByCategory retrieves all posts in a specific category
func (s *PostService) GetPostsByCategory(ctx context.Context, category string) ([]*models.Post, error) {
	return s.postRepo.GetByCategory(ctx, category)
}

// validatePost validates post data
func (s *PostService) validatePost(post *models.Post) error {
	if strings.TrimSpace(post.Title) == "" {
		return errors.New("post title is required")
	}

	if strings.TrimSpace(post.Content) == "" {
		return errors.New("post content is required")
	}

	if strings.TrimSpace(post.AuthorID) == "" {
		return errors.New("post author ID is required")
	}

	return nil
}

// generateSlug generates a URL-friendly slug from a title
func (s *PostService) generateSlug(title string) string {
	slug := strings.ToLower(title)
	slug = strings.TrimSpace(slug)
	
	// Replace spaces with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	
	// Remove special characters (keep only alphanumeric and hyphens)
	var result strings.Builder
	for _, char := range slug {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' {
			result.WriteRune(char)
		}
	}
	
	slug = result.String()
	
	// Remove multiple consecutive hyphens
	for strings.Contains(slug, "--") {
		slug = strings.ReplaceAll(slug, "--", "-")
	}
	
	// Remove leading/trailing hyphens
	slug = strings.Trim(slug, "-")
	
	// Add timestamp to ensure uniqueness (in production, you'd check for duplicates)
	if slug == "" {
		slug = fmt.Sprintf("post-%d", time.Now().Unix())
	} else {
		slug = fmt.Sprintf("%s-%d", slug, time.Now().Unix())
	}
	
	return slug
}


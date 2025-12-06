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

// CommentService handles business logic for comments
type CommentService struct {
	commentRepo interfaces.CommentRepository
	postRepo    interfaces.PostRepository
	userRepo    interfaces.UserRepository
}

// NewCommentService creates a new CommentService
func NewCommentService(
	commentRepo interfaces.CommentRepository,
	postRepo interfaces.PostRepository,
	userRepo interfaces.UserRepository,
) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		postRepo:    postRepo,
		userRepo:    userRepo,
	}
}

// CreateComment creates a new comment with validation
func (s *CommentService) CreateComment(ctx context.Context, comment *models.Comment) error {
	if err := s.validateComment(comment); err != nil {
		return err
	}

	// Verify post exists
	post, err := s.postRepo.GetByID(ctx, comment.PostID)
	if err != nil {
		if err == interfaces.ErrNotFound {
			return fmt.Errorf("post not found: %w", err)
		}
		return fmt.Errorf("failed to verify post: %w", err)
	}

	// Only allow comments on published posts
	if !post.Published {
		return errors.New("cannot comment on unpublished post")
	}

	// Verify author exists
	author, err := s.userRepo.GetByID(ctx, comment.AuthorID)
	if err != nil {
		if err == interfaces.ErrNotFound {
			return fmt.Errorf("author not found: %w", err)
		}
		return fmt.Errorf("failed to verify author: %w", err)
	}

	// Denormalize author name for performance
	comment.AuthorName = author.Name
	if comment.AuthorName == "" {
		comment.AuthorName = author.Username
	}

	// Set timestamps
	now := time.Now()
	comment.CreatedAt = now
	comment.UpdatedAt = now

	return s.commentRepo.Create(ctx, comment)
}

// GetComment retrieves a comment by ID
func (s *CommentService) GetComment(ctx context.Context, id string) (*models.Comment, error) {
	return s.commentRepo.GetByID(ctx, id)
}

// GetCommentsByPost retrieves all comments for a specific post
func (s *CommentService) GetCommentsByPost(ctx context.Context, postID string) ([]*models.Comment, error) {
	// Verify post exists
	_, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return nil, err
	}

	return s.commentRepo.GetByPostID(ctx, postID)
}

// UpdateComment updates an existing comment with validation
func (s *CommentService) UpdateComment(ctx context.Context, id string, comment *models.Comment) error {
	// Verify comment exists
	existing, err := s.commentRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Validate the updated comment
	if err := s.validateComment(comment); err != nil {
		return err
	}

	// Preserve some fields
	comment.ID = id
	comment.PostID = existing.PostID
	comment.AuthorID = existing.AuthorID
	comment.CreatedAt = existing.CreatedAt
	comment.UpdatedAt = time.Now()

	// Preserve author name if not changed
	if comment.AuthorName == "" {
		comment.AuthorName = existing.AuthorName
	}

	return s.commentRepo.Update(ctx, id, comment)
}

// DeleteComment deletes a comment
func (s *CommentService) DeleteComment(ctx context.Context, id string) error {
	// Verify comment exists
	_, err := s.commentRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	return s.commentRepo.Delete(ctx, id)
}

// GetCommentCount returns the number of comments for a post
func (s *CommentService) GetCommentCount(ctx context.Context, postID string) (int, error) {
	return s.commentRepo.CountByPostID(ctx, postID)
}

// validateComment validates comment data
func (s *CommentService) validateComment(comment *models.Comment) error {
	if strings.TrimSpace(comment.Content) == "" {
		return errors.New("comment content is required")
	}

	if strings.TrimSpace(comment.PostID) == "" {
		return errors.New("comment post ID is required")
	}

	if strings.TrimSpace(comment.AuthorID) == "" {
		return errors.New("comment author ID is required")
	}

	return nil
}


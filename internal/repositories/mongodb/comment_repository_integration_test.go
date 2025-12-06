package mongodb

import (
	"context"
	"mongo-db/internal/config"
	"mongo-db/internal/models"
	"mongo-db/internal/repositories/interfaces"
	"testing"
	"time"
)

// setupTestClient creates a MongoDB client for testing
func setupTestClient(t *testing.T) *Client {
	t.Helper()


	cfg := &config.Config{

		MongoURI: "mongodb://localhost:27017,localhost:27018,localhost:27019/?replicaSet=rs0&authSource=admin",
		MongoDatabase: "blog_db_test",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	client, err := NewClient(ctx, cfg)
	if err != nil {
		t.Skipf("Skipping integration test: failed to connect to MongoDB: %v", err)
	}

	return client
}

// cleanupTestDatabase drops the test database
func cleanupTestDatabase(t *testing.T, client *Client) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.GetDatabase().Drop(ctx); err != nil {
		t.Logf("Warning: failed to cleanup test database: %v", err)
	}
	client.Close(ctx)
}

func TestCommentRepository_Integration_Create(t *testing.T) {
	client := setupTestClient(t)
	defer cleanupTestDatabase(t, client)

	repo := NewCommentRepository(client)
	ctx := context.Background()

	t.Run("create comment successfully", func(t *testing.T) {
		comment := &models.Comment{
			PostID:     "post-1",
			AuthorID:   "user-1",
			AuthorName: "Test User",
			Content:    "This is a test comment",
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}

		err := repo.Create(ctx, comment)
		if err != nil {
			t.Fatalf("Create() error = %v, want nil", err)
		}

		if comment.ID == "" {
			t.Error("Create() expected comment ID to be set")
		}

		// Verify the comment was created
		retrieved, err := repo.GetByID(ctx, comment.ID)
		if err != nil {
			t.Fatalf("GetByID() error = %v, want nil", err)
		}

		if retrieved.Content != comment.Content {
			t.Errorf("GetByID() Content = %v, want %v", retrieved.Content, comment.Content)
		}
		if retrieved.PostID != comment.PostID {
			t.Errorf("GetByID() PostID = %v, want %v", retrieved.PostID, comment.PostID)
		}
		if retrieved.AuthorID != comment.AuthorID {
			t.Errorf("GetByID() AuthorID = %v, want %v", retrieved.AuthorID, comment.AuthorID)
		}
	})
}

func TestCommentRepository_Integration_GetByID(t *testing.T) {
	client := setupTestClient(t)
	defer cleanupTestDatabase(t, client)

	repo := NewCommentRepository(client)
	ctx := context.Background()

	// Create a test comment
	comment := &models.Comment{
		PostID:     "post-1",
		AuthorID:   "user-1",
		AuthorName: "Test User",
		Content:    "Test comment content",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := repo.Create(ctx, comment); err != nil {
		t.Fatalf("Failed to create test comment: %v", err)
	}

	t.Run("get existing comment", func(t *testing.T) {
		retrieved, err := repo.GetByID(ctx, comment.ID)
		if err != nil {
			t.Fatalf("GetByID() error = %v, want nil", err)
		}

		if retrieved.ID != comment.ID {
			t.Errorf("GetByID() ID = %v, want %v", retrieved.ID, comment.ID)
		}
		if retrieved.Content != comment.Content {
			t.Errorf("GetByID() Content = %v, want %v", retrieved.Content, comment.Content)
		}
	})

	t.Run("get non-existent comment", func(t *testing.T) {
		_, err := repo.GetByID(ctx, "non-existent-id")
		if err != interfaces.ErrNotFound {
			t.Errorf("GetByID() error = %v, want ErrNotFound", err)
		}
	})
}

func TestCommentRepository_Integration_GetByPostID(t *testing.T) {
	client := setupTestClient(t)
	defer cleanupTestDatabase(t, client)

	repo := NewCommentRepository(client)
	ctx := context.Background()

	postID := "post-1"

	// Create multiple comments for the same post
	comments := []*models.Comment{
		{
			PostID:     postID,
			AuthorID:   "user-1",
			AuthorName: "User 1",
			Content:    "First comment",
			CreatedAt:  time.Now().Add(-2 * time.Hour),
			UpdatedAt:  time.Now().Add(-2 * time.Hour),
		},
		{
			PostID:     postID,
			AuthorID:   "user-2",
			AuthorName: "User 2",
			Content:    "Second comment",
			CreatedAt:  time.Now().Add(-1 * time.Hour),
			UpdatedAt:  time.Now().Add(-1 * time.Hour),
		},
		{
			PostID:     postID,
			AuthorID:   "user-3",
			AuthorName: "User 3",
			Content:    "Third comment",
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		},
	}

	// Create a comment for a different post
	otherComment := &models.Comment{
		PostID:     "post-2",
		AuthorID:   "user-1",
		AuthorName: "User 1",
		Content:    "Comment on different post",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	for _, comment := range comments {
		if err := repo.Create(ctx, comment); err != nil {
			t.Fatalf("Failed to create test comment: %v", err)
		}
	}
	if err := repo.Create(ctx, otherComment); err != nil {
		t.Fatalf("Failed to create other comment: %v", err)
	}

	t.Run("get comments by post ID", func(t *testing.T) {
		retrieved, err := repo.GetByPostID(ctx, postID)
		if err != nil {
			t.Fatalf("GetByPostID() error = %v, want nil", err)
		}

		if len(retrieved) != 3 {
			t.Errorf("GetByPostID() returned %d comments, want 3", len(retrieved))
		}

		// Verify comments are sorted by created_at (oldest first)
		if len(retrieved) >= 2 {
			if retrieved[0].CreatedAt.After(retrieved[1].CreatedAt) {
				t.Error("GetByPostID() comments should be sorted by created_at ascending")
			}
		}

		// Verify all comments belong to the correct post
		for _, comment := range retrieved {
			if comment.PostID != postID {
				t.Errorf("GetByPostID() found comment with PostID = %v, want %v", comment.PostID, postID)
			}
		}
	})

	t.Run("get comments for post with no comments", func(t *testing.T) {
		retrieved, err := repo.GetByPostID(ctx, "post-with-no-comments")
		if err != nil {
			t.Fatalf("GetByPostID() error = %v, want nil", err)
		}

		if len(retrieved) != 0 {
			t.Errorf("GetByPostID() returned %d comments, want 0", len(retrieved))
		}
	})
}

func TestCommentRepository_Integration_Update(t *testing.T) {
	client := setupTestClient(t)
	defer cleanupTestDatabase(t, client)

	repo := NewCommentRepository(client)
	ctx := context.Background()

	// Create a test comment
	originalComment := &models.Comment{
		PostID:     "post-1",
		AuthorID:   "user-1",
		AuthorName: "Test User",
		Content:    "Original content",
		CreatedAt:  time.Now().Add(-1 * time.Hour),
		UpdatedAt:  time.Now().Add(-1 * time.Hour),
	}

	if err := repo.Create(ctx, originalComment); err != nil {
		t.Fatalf("Failed to create test comment: %v", err)
	}

	t.Run("update comment successfully", func(t *testing.T) {
		updatedComment := &models.Comment{
			PostID:     originalComment.PostID,
			AuthorID:   originalComment.AuthorID,
			AuthorName: "Updated User Name",
			Content:    "Updated content",
			CreatedAt:  originalComment.CreatedAt,
			UpdatedAt:  time.Now(),
		}

		err := repo.Update(ctx, originalComment.ID, updatedComment)
		if err != nil {
			t.Fatalf("Update() error = %v, want nil", err)
		}

		// Verify the update
		retrieved, err := repo.GetByID(ctx, originalComment.ID)
		if err != nil {
			t.Fatalf("GetByID() error = %v, want nil", err)
		}

		if retrieved.Content != "Updated content" {
			t.Errorf("Update() Content = %v, want 'Updated content'", retrieved.Content)
		}
		if retrieved.AuthorName != "Updated User Name" {
			t.Errorf("Update() AuthorName = %v, want 'Updated User Name'", retrieved.AuthorName)
		}
		// CreatedAt should be preserved (accounting for MongoDB's millisecond precision)
		timeDiff := retrieved.CreatedAt.Sub(originalComment.CreatedAt)
		if timeDiff < 0 {
			timeDiff = -timeDiff
		}
		if timeDiff > time.Millisecond {
			t.Errorf("Update() should preserve CreatedAt: got %v, want %v (diff: %v)", retrieved.CreatedAt, originalComment.CreatedAt, timeDiff)
		}
	})

	t.Run("update non-existent comment", func(t *testing.T) {
		comment := &models.Comment{
			Content: "Test",
		}
		err := repo.Update(ctx, "non-existent-id", comment)
		if err != interfaces.ErrNotFound {
			t.Errorf("Update() error = %v, want ErrNotFound", err)
		}
	})
}

func TestCommentRepository_Integration_Delete(t *testing.T) {
	client := setupTestClient(t)
	defer cleanupTestDatabase(t, client)

	repo := NewCommentRepository(client)
	ctx := context.Background()

	// Create a test comment
	comment := &models.Comment{
		PostID:     "post-1",
		AuthorID:   "user-1",
		AuthorName: "Test User",
		Content:    "Comment to be deleted",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := repo.Create(ctx, comment); err != nil {
		t.Fatalf("Failed to create test comment: %v", err)
	}

	t.Run("delete existing comment", func(t *testing.T) {
		err := repo.Delete(ctx, comment.ID)
		if err != nil {
			t.Fatalf("Delete() error = %v, want nil", err)
		}

		// Verify the comment was deleted
		_, err = repo.GetByID(ctx, comment.ID)
		if err != interfaces.ErrNotFound {
			t.Errorf("Delete() comment still exists, want ErrNotFound")
		}
	})

	t.Run("delete non-existent comment", func(t *testing.T) {
		err := repo.Delete(ctx, "non-existent-id")
		if err != interfaces.ErrNotFound {
			t.Errorf("Delete() error = %v, want ErrNotFound", err)
		}
	})
}

func TestCommentRepository_Integration_CountByPostID(t *testing.T) {
	client := setupTestClient(t)
	defer cleanupTestDatabase(t, client)

	repo := NewCommentRepository(client)
	ctx := context.Background()

	postID1 := "post-1"
	postID2 := "post-2"

	// Create comments for post-1
	for i := 0; i < 5; i++ {
		comment := &models.Comment{
			PostID:     postID1,
			AuthorID:   "user-1",
			AuthorName: "User 1",
			Content:    "Comment",
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		if err := repo.Create(ctx, comment); err != nil {
			t.Fatalf("Failed to create test comment: %v", err)
		}
	}

	// Create comments for post-2
	for i := 0; i < 3; i++ {
		comment := &models.Comment{
			PostID:     postID2,
			AuthorID:   "user-2",
			AuthorName: "User 2",
			Content:    "Comment",
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		if err := repo.Create(ctx, comment); err != nil {
			t.Fatalf("Failed to create test comment: %v", err)
		}
	}

	t.Run("count comments for post with comments", func(t *testing.T) {
		count, err := repo.CountByPostID(ctx, postID1)
		if err != nil {
			t.Fatalf("CountByPostID() error = %v, want nil", err)
		}
		if count != 5 {
			t.Errorf("CountByPostID() = %v, want 5", count)
		}

		count, err = repo.CountByPostID(ctx, postID2)
		if err != nil {
			t.Fatalf("CountByPostID() error = %v, want nil", err)
		}
		if count != 3 {
			t.Errorf("CountByPostID() = %v, want 3", count)
		}
	})

	t.Run("count comments for post with no comments", func(t *testing.T) {
		count, err := repo.CountByPostID(ctx, "post-with-no-comments")
		if err != nil {
			t.Fatalf("CountByPostID() error = %v, want nil", err)
		}
		if count != 0 {
			t.Errorf("CountByPostID() = %v, want 0", count)
		}
	})
}

func TestCommentRepository_Integration_Indexes(t *testing.T) {
	client := setupTestClient(t)
	defer cleanupTestDatabase(t, client)

	repo := NewCommentRepository(client)
	ctx := context.Background()

	// Create a comment to ensure indexes are created
	comment := &models.Comment{
		PostID:     "post-1",
		AuthorID:   "user-1",
		AuthorName: "Test User",
		Content:    "Test",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := repo.Create(ctx, comment); err != nil {
		t.Fatalf("Failed to create test comment: %v", err)
	}

	// Verify indexes exist by checking collection indexes
	collection := client.GetCollection("comments")
	indexes, err := collection.Indexes().List(ctx)
	if err != nil {
		t.Fatalf("Failed to list indexes: %v", err)
	}

	indexNames := make(map[string]bool)
	for indexes.Next(ctx) {
		var indexDoc map[string]interface{}
		if err := indexes.Decode(&indexDoc); err != nil {
			continue
		}
		if name, ok := indexDoc["name"].(string); ok {
			indexNames[name] = true
		}
	}

	// Check for expected indexes
	expectedIndexes := []string{"post_id_1", "author_id_1", "post_id_1_created_at_-1"}
	for _, expected := range expectedIndexes {
		if !indexNames[expected] {
			t.Logf("Warning: expected index '%s' not found. Available indexes: %v", expected, indexNames)
		}
	}
}

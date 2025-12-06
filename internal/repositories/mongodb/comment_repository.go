package mongodb

import (
	"context"
	"fmt"
	"mongo-db/internal/models"
	"mongo-db/internal/repositories/interfaces"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const commentsCollection = "comments"

// CommentRepository implements CommentRepository interface for MongoDB
type CommentRepository struct {
	collection *mongo.Collection
}

// NewCommentRepository creates a new MongoDB comment repository
func NewCommentRepository(client *Client) *CommentRepository {
	repo := &CommentRepository{
		collection: client.GetCollection(commentsCollection),
	}
	repo.createIndexes(context.Background())
	return repo
}

// createIndexes creates necessary indexes for comments collection
func (r *CommentRepository) createIndexes(ctx context.Context) {
	// Index on post_id for fast lookups
	postIDIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "post_id", Value: 1}},
	}

	// Index on author_id
	authorIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "author_id", Value: 1}},
	}

	// Compound index for post_id and created_at (for sorting comments by post)
	compoundIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "post_id", Value: 1},
			{Key: "created_at", Value: -1},
		},
	}

	indexes := []mongo.IndexModel{
		postIDIndex,
		authorIndex,
		compoundIndex,
	}

	_, _ = r.collection.Indexes().CreateMany(ctx, indexes)
}

// Create creates a new comment
func (r *CommentRepository) Create(ctx context.Context, comment *models.Comment) error {
	if comment.ID == "" {
		comment.ID = primitive.NewObjectID().Hex()
	}

	_, err := r.collection.InsertOne(ctx, comment)
	if err != nil {
		return fmt.Errorf("failed to create comment: %w", err)
	}

	return nil
}

// GetByID retrieves a comment by its ID
func (r *CommentRepository) GetByID(ctx context.Context, id string) (*models.Comment, error) {
	var comment models.Comment
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&comment)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, interfaces.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get comment: %w", err)
	}

	return &comment, nil
}

// GetByPostID retrieves all comments for a specific post
func (r *CommentRepository) GetByPostID(ctx context.Context, postID string) ([]*models.Comment, error) {
	filter := bson.M{"post_id": postID}
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}}) // Oldest first

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find comments: %w", err)
	}
	defer cursor.Close(ctx)

	var comments []*models.Comment
	if err := cursor.All(ctx, &comments); err != nil {
		return nil, fmt.Errorf("failed to decode comments: %w", err)
	}

	return comments, nil
}

// Update updates an existing comment
func (r *CommentRepository) Update(ctx context.Context, id string, comment *models.Comment) error {
	update := bson.M{
		"$set": bson.M{
			"content":     comment.Content,
			"author_name": comment.AuthorName,
			"updated_at":  comment.UpdatedAt,
		},
	}

	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		update,
	)
	if err != nil {
		return fmt.Errorf("failed to update comment: %w", err)
	}

	if result.MatchedCount == 0 {
		return interfaces.ErrNotFound
	}

	return nil
}

// Delete deletes a comment by ID
func (r *CommentRepository) Delete(ctx context.Context, id string) error {
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("failed to delete comment: %w", err)
	}

	if result.DeletedCount == 0 {
		return interfaces.ErrNotFound
	}

	return nil
}

// CountByPostID returns the number of comments for a post
func (r *CommentRepository) CountByPostID(ctx context.Context, postID string) (int, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{"post_id": postID})
	if err != nil {
		return 0, fmt.Errorf("failed to count comments: %w", err)
	}

	return int(count), nil
}

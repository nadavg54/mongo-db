package mongodb

import (
	"context"
	"fmt"
	"mongo-db/internal/models"
	"mongo-db/internal/repositories/interfaces"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const postsCollection = "posts"

// PostRepository implements PostRepository interface for MongoDB
type PostRepository struct {
	collection *mongo.Collection
}

// NewPostRepository creates a new MongoDB post repository
func NewPostRepository(client *Client) *PostRepository {
	repo := &PostRepository{
		collection: client.GetCollection(postsCollection),
	}
	repo.createIndexes(context.Background())
	return repo
}

// createIndexes creates necessary indexes for posts collection
func (r *PostRepository) createIndexes(ctx context.Context) {
	// Index on slug for fast lookups
	slugIndex := mongo.IndexModel{
		Keys:    bson.D{{Key: "slug", Value: 1}},
		Options: options.Index().SetUnique(true),
	}

	// Index on author_id for filtering
	authorIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "author_id", Value: 1}},
	}

	// Index on published status
	publishedIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "published", Value: 1}},
	}

	// Text index for search
	textIndex := mongo.IndexModel{
		Keys: bson.D{
			{Key: "title", Value: "text"},
			{Key: "content", Value: "text"},
		},
	}

	// Index on tags for filtering
	tagsIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "tags", Value: 1}},
	}

	// Index on categories for filtering
	categoriesIndex := mongo.IndexModel{
		Keys: bson.D{{Key: "categories", Value: 1}},
	}

	indexes := []mongo.IndexModel{
		slugIndex,
		authorIndex,
		publishedIndex,
		textIndex,
		tagsIndex,
		categoriesIndex,
	}

	_, _ = r.collection.Indexes().CreateMany(ctx, indexes)
}

// Create creates a new post
func (r *PostRepository) Create(ctx context.Context, post *models.Post) error {
	if post.ID == "" {
		post.ID = primitive.NewObjectID().Hex()
	}

	_, err := r.collection.InsertOne(ctx, post)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return interfaces.ErrDuplicateKey
		}
		return fmt.Errorf("failed to create post: %w", err)
	}

	return nil
}

// GetByID retrieves a post by its ID
func (r *PostRepository) GetByID(ctx context.Context, id string) (*models.Post, error) {
	var post models.Post
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&post)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, interfaces.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	return &post, nil
}

// GetBySlug retrieves a post by its slug
func (r *PostRepository) GetBySlug(ctx context.Context, slug string) (*models.Post, error) {
	var post models.Post
	err := r.collection.FindOne(ctx, bson.M{"slug": slug}).Decode(&post)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, interfaces.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get post by slug: %w", err)
	}

	return &post, nil
}

// GetAll retrieves all posts with optional filters
func (r *PostRepository) GetAll(ctx context.Context, filters interfaces.PostFilters) ([]*models.Post, error) {
	filter := bson.M{}

	// Apply filters
	if filters.Published != nil {
		filter["published"] = *filters.Published
	}

	if filters.AuthorID != nil {
		filter["author_id"] = *filters.AuthorID
	}

	if len(filters.Tags) > 0 {
		filter["tags"] = bson.M{"$in": filters.Tags}
	}

	if len(filters.Categories) > 0 {
		filter["categories"] = bson.M{"$in": filters.Categories}
	}

	// Build query options
	opts := options.Find()
	if filters.Limit > 0 {
		opts.SetLimit(int64(filters.Limit))
	}
	if filters.Offset > 0 {
		opts.SetSkip(int64(filters.Offset))
	}
	opts.SetSort(bson.D{{Key: "created_at", Value: -1}}) // Sort by newest first

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to find posts: %w", err)
	}
	defer cursor.Close(ctx)

	var posts []*models.Post
	if err := cursor.All(ctx, &posts); err != nil {
		return nil, fmt.Errorf("failed to decode posts: %w", err)
	}

	return posts, nil
}

// Update updates an existing post
func (r *PostRepository) Update(ctx context.Context, id string, post *models.Post) error {
	update := bson.M{
		"$set": bson.M{
			"title":       post.Title,
			"content":     post.Content,
			"author_id":   post.AuthorID,
			"author_name": post.AuthorName,
			"slug":        post.Slug,
			"tags":        post.Tags,
			"categories":  post.Categories,
			"published":   post.Published,
			"updated_at":  time.Now(),
		},
	}

	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		update,
	)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return interfaces.ErrDuplicateKey
		}
		return fmt.Errorf("failed to update post: %w", err)
	}

	if result.MatchedCount == 0 {
		return interfaces.ErrNotFound
	}

	return nil
}

// Delete deletes a post by ID
func (r *PostRepository) Delete(ctx context.Context, id string) error {
	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}

	if result.DeletedCount == 0 {
		return interfaces.ErrNotFound
	}

	return nil
}

// IncrementViewCount increments the view count for a post
func (r *PostRepository) IncrementViewCount(ctx context.Context, id string) error {
	result, err := r.collection.UpdateOne(
		ctx,
		bson.M{"_id": id},
		bson.M{"$inc": bson.M{"view_count": 1}},
	)
	if err != nil {
		return fmt.Errorf("failed to increment view count: %w", err)
	}

	if result.MatchedCount == 0 {
		return interfaces.ErrNotFound
	}

	return nil
}

// Search performs a text search on posts
func (r *PostRepository) Search(ctx context.Context, query string) ([]*models.Post, error) {
	filter := bson.M{
		"$text": bson.M{"$search": query},
	}

	opts := options.Find().SetSort(bson.D{{Key: "score", Value: bson.M{"$meta": "textScore"}}})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("failed to search posts: %w", err)
	}
	defer cursor.Close(ctx)

	var posts []*models.Post
	if err := cursor.All(ctx, &posts); err != nil {
		return nil, fmt.Errorf("failed to decode posts: %w", err)
	}

	return posts, nil
}

// GetByAuthor retrieves all posts by a specific author
func (r *PostRepository) GetByAuthor(ctx context.Context, authorID string) ([]*models.Post, error) {
	return r.GetAll(ctx, interfaces.PostFilters{
		AuthorID: &authorID,
	})
}

// GetByTag retrieves all posts with a specific tag
func (r *PostRepository) GetByTag(ctx context.Context, tag string) ([]*models.Post, error) {
	return r.GetAll(ctx, interfaces.PostFilters{
		Tags: []string{tag},
	})
}

// GetByCategory retrieves all posts in a specific category
func (r *PostRepository) GetByCategory(ctx context.Context, category string) ([]*models.Post, error) {
	return r.GetAll(ctx, interfaces.PostFilters{
		Categories: []string{category},
	})
}

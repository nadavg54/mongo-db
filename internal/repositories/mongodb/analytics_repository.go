package mongodb

import (
	"context"
	"fmt"
	"mongo-db/internal/models"
	"mongo-db/internal/repositories/interfaces"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// AnalyticsRepository implements AnalyticsRepository interface for MongoDB
// This demonstrates MongoDB aggregation pipelines
type AnalyticsRepository struct {
	postsCollection    *mongo.Collection
	commentsCollection *mongo.Collection
}

// NewAnalyticsRepository creates a new MongoDB analytics repository
func NewAnalyticsRepository(client *Client) *AnalyticsRepository {
	return &AnalyticsRepository{
		postsCollection:    client.GetCollection("posts"),
		commentsCollection: client.GetCollection("comments"),
	}
}

// GetPostStats retrieves statistics for a specific post
func (r *AnalyticsRepository) GetPostStats(ctx context.Context, postID string) (*models.PostStats, error) {
	// Get post view count
	var post models.Post
	err := r.postsCollection.FindOne(ctx, bson.M{"_id": postID}).Decode(&post)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, interfaces.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	// Count comments for this post
	commentCount, err := r.commentsCollection.CountDocuments(ctx, bson.M{"post_id": postID})
	if err != nil {
		return nil, fmt.Errorf("failed to count comments: %w", err)
	}

	return &models.PostStats{
		PostID:       postID,
		ViewCount:    post.ViewCount,
		CommentCount: int(commentCount),
	}, nil
}

// GetPopularPosts retrieves the most popular posts using aggregation
func (r *AnalyticsRepository) GetPopularPosts(ctx context.Context, limit int) ([]*models.PopularPost, error) {
	// Aggregation pipeline to join posts with comment counts and sort by popularity
	pipeline := mongo.Pipeline{
		// Stage 1: Lookup comments to count them
		{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "comments"},
			{Key: "localField", Value: "_id"},
			{Key: "foreignField", Value: "post_id"},
			{Key: "as", Value: "comments"},
		}}},
		// Stage 2: Add computed fields
		{{Key: "$addFields", Value: bson.D{
			{Key: "comment_count", Value: bson.D{{Key: "$size", Value: "$comments"}}},
			{Key: "popularity_score", Value: bson.D{
				{Key: "$add", Value: bson.A{
					"$view_count",
					bson.D{{Key: "$multiply", Value: bson.A{"$comment_count", 10}}},
				}},
			}},
		}}},
		// Stage 3: Project only needed fields
		{{Key: "$project", Value: bson.D{
			{Key: "_id", Value: 1},
			{Key: "title", Value: 1},
			{Key: "view_count", Value: 1},
			{Key: "comment_count", Value: 1},
		}}},
		// Stage 4: Sort by popularity score
		{{Key: "$sort", Value: bson.D{{Key: "popularity_score", Value: -1}}}},
		// Stage 5: Limit results
		{{Key: "$limit", Value: limit}},
	}

	cursor, err := r.postsCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate popular posts: %w", err)
	}
	defer cursor.Close(ctx)

	var results []struct {
		ID           string `bson:"_id"`
		Title        string `bson:"title"`
		ViewCount    int    `bson:"view_count"`
		CommentCount int    `bson:"comment_count"`
	}

	if err := cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("failed to decode popular posts: %w", err)
	}

	popularPosts := make([]*models.PopularPost, len(results))
	for i, result := range results {
		popularPosts[i] = &models.PopularPost{
			PostID:       result.ID,
			Title:        result.Title,
			ViewCount:    result.ViewCount,
			CommentCount: result.CommentCount,
		}
	}

	return popularPosts, nil
}

// GetTagStats retrieves statistics for all tags using aggregation
func (r *AnalyticsRepository) GetTagStats(ctx context.Context) ([]*models.TagStats, error) {
	pipeline := mongo.Pipeline{
		// Stage 1: Unwind tags array
		{{Key: "$unwind", Value: "$tags"}},
		// Stage 2: Group by tag and count
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$tags"},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
		// Stage 3: Rename _id to tag
		{{Key: "$project", Value: bson.D{
			{Key: "tag", Value: "$_id"},
			{Key: "count", Value: 1},
			{Key: "_id", Value: 0},
		}}},
		// Stage 4: Sort by count descending
		{{Key: "$sort", Value: bson.D{{Key: "count", Value: -1}}}},
	}

	cursor, err := r.postsCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate tag stats: %w", err)
	}
	defer cursor.Close(ctx)

	var tagStats []*models.TagStats
	if err := cursor.All(ctx, &tagStats); err != nil {
		return nil, fmt.Errorf("failed to decode tag stats: %w", err)
	}

	return tagStats, nil
}

// GetCategoryStats retrieves statistics for all categories using aggregation
func (r *AnalyticsRepository) GetCategoryStats(ctx context.Context) ([]*models.CategoryStats, error) {
	pipeline := mongo.Pipeline{
		// Stage 1: Unwind categories array
		{{Key: "$unwind", Value: "$categories"}},
		// Stage 2: Group by category and count
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$categories"},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
		// Stage 3: Rename _id to category
		{{Key: "$project", Value: bson.D{
			{Key: "category", Value: "$_id"},
			{Key: "count", Value: 1},
			{Key: "_id", Value: 0},
		}}},
		// Stage 4: Sort by count descending
		{{Key: "$sort", Value: bson.D{{Key: "count", Value: -1}}}},
	}

	cursor, err := r.postsCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate category stats: %w", err)
	}
	defer cursor.Close(ctx)

	var categoryStats []*models.CategoryStats
	if err := cursor.All(ctx, &categoryStats); err != nil {
		return nil, fmt.Errorf("failed to decode category stats: %w", err)
	}

	return categoryStats, nil
}

// GetPostsByDateRange retrieves posts created within a date range
func (r *AnalyticsRepository) GetPostsByDateRange(ctx context.Context, startDate, endDate string) ([]*models.Post, error) {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start date format: %w", err)
	}

	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end date format: %w", err)
	}

	// Set end date to end of day
	end = end.Add(24 * time.Hour).Add(-1 * time.Second)

	filter := bson.M{
		"created_at": bson.M{
			"$gte": start,
			"$lte": end,
		},
	}

	cursor, err := r.postsCollection.Find(ctx, filter)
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

// GetAuthorStats retrieves statistics for posts by author
func (r *AnalyticsRepository) GetAuthorStats(ctx context.Context, authorID string) (*models.PostStats, error) {
	// Aggregation pipeline to get author stats
	pipeline := mongo.Pipeline{
		// Stage 1: Match posts by author
		{{Key: "$match", Value: bson.D{{Key: "author_id", Value: authorID}}}},
		// Stage 2: Lookup comments
		{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "comments"},
			{Key: "localField", Value: "_id"},
			{Key: "foreignField", Value: "post_id"},
			{Key: "as", Value: "comments"},
		}}},
		// Stage 3: Group and sum
		{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: nil},
			{Key: "total_views", Value: bson.D{{Key: "$sum", Value: "$view_count"}}},
			{Key: "total_comments", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$size", Value: "$comments"}}}}},
		}}},
	}

	cursor, err := r.postsCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate author stats: %w", err)
	}
	defer cursor.Close(ctx)

	var result struct {
		TotalViews    int `bson:"total_views"`
		TotalComments int `bson:"total_comments"`
	}

	if cursor.Next(ctx) {
		if err := cursor.Decode(&result); err != nil {
			return nil, fmt.Errorf("failed to decode author stats: %w", err)
		}
	} else {
		// No posts found for this author
		return &models.PostStats{
			PostID:       authorID,
			ViewCount:    0,
			CommentCount: 0,
		}, nil
	}

	return &models.PostStats{
		PostID:       authorID,
		ViewCount:    result.TotalViews,
		CommentCount: result.TotalComments,
	}, nil
}

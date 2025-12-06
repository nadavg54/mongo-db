package mongodb

import (
	"context"
	"mongo-db/internal/config"
	"mongo-db/internal/repositories/interfaces"
)

// MongoDBFactoryImpl implements the RepositoryFactory interface
type MongoDBFactoryImpl struct {
	client *Client
}

// NewMongoDBFactory creates a MongoDB repository factory
func NewMongoDBFactory(cfg *config.Config) (interfaces.RepositoryFactory, error) {
	ctx := context.Background()
	client, err := NewClient(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return &MongoDBFactoryImpl{client: client}, nil
}

// CreatePostRepository creates a MongoDB post repository
func (f *MongoDBFactoryImpl) CreatePostRepository(ctx context.Context) (interfaces.PostRepository, error) {
	return NewPostRepository(f.client), nil
}

// CreateCommentRepository creates a MongoDB comment repository
func (f *MongoDBFactoryImpl) CreateCommentRepository(ctx context.Context) (interfaces.CommentRepository, error) {
	return NewCommentRepository(f.client), nil
}

// CreateUserRepository creates a MongoDB user repository
func (f *MongoDBFactoryImpl) CreateUserRepository(ctx context.Context) (interfaces.UserRepository, error) {
	return NewUserRepository(f.client), nil
}

// CreateAnalyticsRepository creates a MongoDB analytics repository
func (f *MongoDBFactoryImpl) CreateAnalyticsRepository(ctx context.Context) (interfaces.AnalyticsRepository, error) {
	return NewAnalyticsRepository(f.client), nil
}

// Close closes the MongoDB connection
func (f *MongoDBFactoryImpl) Close() error {
	if f.client != nil {
		return f.client.Close(context.Background())
	}
	return nil
}

// init registers the factory implementation
func init() {
	interfaces.RegisterMongoDBFactory(NewMongoDBFactory)
}

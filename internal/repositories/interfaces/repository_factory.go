package interfaces

import (
	"context"
	"mongo-db/internal/config"
)

// RepositoryFactory creates repository instances based on configuration
type RepositoryFactory interface {
	CreatePostRepository(ctx context.Context) (PostRepository, error)
	CreateCommentRepository(ctx context.Context) (CommentRepository, error)
	CreateUserRepository(ctx context.Context) (UserRepository, error)
	CreateAnalyticsRepository(ctx context.Context) (AnalyticsRepository, error)
	Close() error
}

// FactoryFunc is a function type for creating factories
type FactoryFunc func(*config.Config) (RepositoryFactory, error)

var (
	mongodbFactoryFunc    FactoryFunc
	postgresqlFactoryFunc  FactoryFunc
)

// RegisterMongoDBFactory registers the MongoDB factory function
func RegisterMongoDBFactory(fn FactoryFunc) {
	mongodbFactoryFunc = fn
}

// RegisterPostgreSQLFactory registers the PostgreSQL factory function
func RegisterPostgreSQLFactory(fn FactoryFunc) {
	postgresqlFactoryFunc = fn
}

// NewRepositoryFactory creates a repository factory based on the database type
func NewRepositoryFactory(cfg *config.Config) (RepositoryFactory, error) {
	switch cfg.DBType {
	case "mongodb":
		if mongodbFactoryFunc == nil {
			return nil, ErrUnsupportedDatabase
		}
		return mongodbFactoryFunc(cfg)
	case "postgresql":
		if postgresqlFactoryFunc == nil {
			return nil, ErrUnsupportedDatabase
		}
		return postgresqlFactoryFunc(cfg)
	default:
		return nil, ErrUnsupportedDatabase
	}
}


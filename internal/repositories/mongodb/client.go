package mongodb

import (
	"context"
	"fmt"
	"time"

	"mongo-db/internal/config"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Client wraps MongoDB client and database
type Client struct {
	client   *mongo.Client
	database *mongo.Database
}

// NewClient creates a new MongoDB client and connects to the database
func NewClient(ctx context.Context, cfg *config.Config) (*Client, error) {

	clientConfiguration := createClientConfiguration(cfg)

	ctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientConfiguration)
	if err != nil {
		fmt.Printf("[MongoDB Client] Connection failed: %v\n", err)
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	databases, err := client.ListDatabaseNames(ctx, map[string]interface{}{})
	if err != nil {
		fmt.Printf("[MongoDB Client] Connection verification failed: %v\n", err)
		fmt.Printf("[MongoDB Client] Error type: %T\n", err)
		return nil, fmt.Errorf("failed to verify MongoDB connection: %w", err)
	}

	fmt.Printf("[MongoDB Client] Connection verified! Found %d databases\n", len(databases))
	database := client.Database(cfg.MongoDatabase)

	return &Client{
		client:   client,
		database: database,
	}, nil
}

func createClientConfiguration(cfg *config.Config) *options.ClientOptions {
	clientOptions := options.Client().ApplyURI(cfg.MongoURI)
	printClientOptionDerivedFromURL(clientOptions)
	setAdditionalClientParams(clientOptions)
	return clientOptions
}

func setAdditionalClientParams(clientOptions *options.ClientOptions) {
	serverSelectionTimeout := 100 * time.Second
	clientOptions.SetServerSelectionTimeout(serverSelectionTimeout)

	connectTimeout := 100 * time.Second
	clientOptions.SetConnectTimeout(connectTimeout)

	// Set read preference to primaryPreferred - this allows the driver to work with just the primary
	// even if secondaries aren't reachable (similar to how mongo CLI behaves)
	clientOptions.SetReadPreference(readpref.PrimaryPreferred())

	// Set retry writes to false for replica sets (can help with connection issues)
	clientOptions.SetRetryWrites(false)
}

func printClientOptionDerivedFromURL(clientOptions *options.ClientOptions) {
	if clientOptions.ReplicaSet != nil {
		fmt.Printf("[MongoDB Client] ReplicaSet: %s\n", *clientOptions.ReplicaSet)
	}
	if clientOptions.Hosts != nil {
		fmt.Printf("[MongoDB Client] Hosts: %v\n", clientOptions.Hosts)
	}
	if clientOptions.Auth != nil && clientOptions.Auth.AuthSource != "" {
		fmt.Printf("[MongoDB Client] AuthSource: %s\n", clientOptions.Auth.AuthSource)
	}
	if clientOptions.ServerSelectionTimeout != nil {
		fmt.Printf("[MongoDB Client] ServerSelectionTimeout: %v\n", *clientOptions.ServerSelectionTimeout)
	}
	if clientOptions.ConnectTimeout != nil {
		fmt.Printf("[MongoDB Client] ConnectTimeout: %v\n", *clientOptions.ConnectTimeout)
	}
}

func (c *Client) GetDatabase() *mongo.Database {
	return c.database
}

func (c *Client) GetCollection(name string) *mongo.Collection {
	return c.database.Collection(name)
}

func (c *Client) Close(ctx context.Context) error {
	if c.client != nil {
		return c.client.Disconnect(ctx)
	}
	return nil
}

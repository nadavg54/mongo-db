# MongoDB Integration Tests

This directory contains integration tests for MongoDB repositories. These tests require a running MongoDB instance.

## Prerequisites

1. **MongoDB must be running locally**
   - Default connection: `mongodb://localhost:27017`
   - Can be started with: `mongod` or via Docker: `docker run -d -p 27017:27017 mongo`

## Running Integration Tests

### Run all integration tests:
```bash
go test ./internal/repositories/mongodb -v -run Integration
```

### Run specific integration test:
```bash
go test ./internal/repositories/mongodb -v -run TestCommentRepository_Integration_Create
```

### Run with MongoDB connection string:
```bash
MONGODB_URI="mongodb://localhost:27017" go test ./internal/repositories/mongodb -v -run Integration
```

## Test Database

- Tests use a separate test database: `blog_db_test`
- The test database is **automatically dropped** after each test run
- This ensures tests don't interfere with each other or with production data

## Test Behavior

- **If MongoDB is not running**: Tests will be **skipped** (not failed)
- **If MongoDB is running**: Tests will execute and verify actual database operations

## What's Tested

The integration tests verify:

1. **Create** - Creating comments in MongoDB
2. **GetByID** - Retrieving comments by ID
3. **GetByPostID** - Retrieving all comments for a post (with sorting)
4. **Update** - Updating comment content and metadata
5. **Delete** - Deleting comments
6. **CountByPostID** - Counting comments per post
7. **Indexes** - Verifying database indexes are created correctly

## Example: Starting MongoDB with Docker

```bash
# Start MongoDB container
docker run -d --name mongodb-test -p 27017:27017 mongo:latest

# Run tests
go test ./internal/repositories/mongodb -v -run Integration

# Stop MongoDB container (when done)
docker stop mongodb-test
docker rm mongodb-test
```


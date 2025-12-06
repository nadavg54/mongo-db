#!/bin/bash

echo "Stopping and removing containers (and volumes)..."

docker compose down -v
sleep 5


echo "Starting up MongoDB replica set containers..."
docker compose up -d

echo "Waiting for MongoDB containers to be fully started..."
sleep 10

echo "Initiating the replica set..."
docker exec mongo1 mongosh --eval 'rs.initiate({
  _id: "rs0",
  members: [
    { _id: 0, host: "mongo1:27017" },
    { _id: 1, host: "mongo2:27017" },
    { _id: 2, host: "mongo3:27017" }
  ]
})'

echo "Replica set initialization command sent."


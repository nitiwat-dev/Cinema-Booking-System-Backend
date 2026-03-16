package db

import (
	"context"
	"os"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client

func ConnectMongo() {

	uri := os.Getenv("MONGO_URI")

	client, _ := mongo.Connect(
		context.Background(),
		options.Client().ApplyURI(uri),
	)

	Client = client
}

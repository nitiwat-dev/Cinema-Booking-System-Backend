package services

import (
	"cinema-backend/db"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func LogEvent(event string, data interface{}) {

	collection := db.Client.Database("cinema").Collection("logs")

	doc := bson.M{
		"event": event,
		"data":  data,
		"time":  time.Now(),
	}

	collection.InsertOne(context.Background(), doc)
}

package handlers

import (
	"cinema-backend/db"
	"cinema-backend/redis"

	"github.com/gin-gonic/gin"
)

func ResetSystem(c *gin.Context) {

	collection := db.Client.Database("cinema").Collection("bookings")

	collection.DeleteMany(redis.Ctx, map[string]interface{}{})

	redis.Client.FlushAll(redis.Ctx)

	c.JSON(200, gin.H{
		"message": "system reset complete",
	})
}

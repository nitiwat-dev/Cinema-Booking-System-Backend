package handlers

import (
	"cinema-backend/db"
	"cinema-backend/redis"
	"cinema-backend/services"

	"github.com/gin-gonic/gin"
	goredis "github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
)

func Ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "server running",
	})
}

func GetSeats(c *gin.Context) {

	seats := []string{"A1", "A2", "A3", "A4"}

	var result []gin.H

	collection := db.Client.Database("cinema").Collection("bookings")

	for _, seat := range seats {

		count, _ := collection.CountDocuments(
			redis.Ctx,
			bson.M{"seat_id": seat},
		)

		if count > 0 {

			result = append(result, gin.H{
				"seat":   seat,
				"status": "BOOKED",
			})

			continue
		}

		val, err := redis.Client.Get(redis.Ctx, "seat:"+seat).Result()

		if err == nil && val != "" {

			result = append(result, gin.H{
				"seat":   seat,
				"status": "LOCKED",
			})

			continue
		}

		result = append(result, gin.H{
			"seat":   seat,
			"status": "AVAILABLE",
		})
	}

	c.JSON(200, result)
}

func LockSeat(c *gin.Context) {

	var req struct {
		SeatID string `json:"seat_id"`
		UserID string `json:"user_id"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "invalid request"})
		return
	}

	collection := db.Client.Database("cinema").Collection("bookings")

	count, _ := collection.CountDocuments(
		redis.Ctx,
		bson.M{"seat_id": req.SeatID},
	)

	if count > 0 {
		c.JSON(400, gin.H{
			"error": "seat already booked",
		})
		return
	}

	ok, _ := services.LockSeat(req.SeatID, req.UserID)

	if !ok {
		c.JSON(400, gin.H{
			"error": "seat already locked",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "seat locked",
	})
}

func ConfirmBooking(c *gin.Context) {

	var req struct {
		UserID string `json:"user_id"`
		SeatID string `json:"seat_id"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	key := "seat:" + req.SeatID

	val, err := redis.Client.Get(redis.Ctx, key).Result()

	if err == goredis.Nil {
		c.JSON(400, gin.H{"error": "seat not locked"})
		return
	}

	if err != nil {
		c.JSON(500, gin.H{"error": "redis error"})
		return
	}

	if val != req.UserID {
		c.JSON(403, gin.H{"error": "seat locked by another user"})
		return
	}

	collection := db.Client.Database("cinema").Collection("bookings")

	count, _ := collection.CountDocuments(
		redis.Ctx,
		bson.M{"seat_id": req.SeatID},
	)

	if count > 0 {
		c.JSON(409, gin.H{
			"error": "seat already booked",
		})
		return
	}

	_, err = collection.InsertOne(redis.Ctx, bson.M{
		"user_id": req.UserID,
		"seat_id": req.SeatID,
	})

	if err != nil {
		c.JSON(500, gin.H{"error": "booking failed"})
		return
	}

	redis.Client.Del(redis.Ctx, key)

	c.JSON(200, gin.H{
		"message": "booking confirmed",
	})
}

func GetBookings(c *gin.Context) {

	bookings, err := services.GetBookings()

	if err != nil {
		c.JSON(500, gin.H{
			"error": "failed to fetch bookings",
		})
		return
	}

	c.JSON(200, bookings)
}

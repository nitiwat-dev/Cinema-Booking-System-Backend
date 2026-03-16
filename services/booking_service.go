package services

import (
	"cinema-backend/db"
	mq "cinema-backend/message"
	"cinema-backend/redis"
	"cinema-backend/websocket"

	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func LockSeat(seatID string, userID string) (bool, error) {

	key := "seat:" + seatID

	ok, err := redis.Client.SetNX(
		redis.Ctx,
		key,
		userID,
		5*time.Minute,
	).Result()

	if err != nil {
		return false, err
	}

	if ok {
		websocket.BroadcastSeatUpdate(seatID, "LOCKED")
		LogEvent("SEAT_LOCKED", seatID)
	}

	return ok, nil
}

func ConfirmBooking(seatID string, userID string) error {

	key := "seat:" + seatID

	lockUser, err := redis.Client.Get(redis.Ctx, key).Result()

	if err != nil {
		return err
	}

	if lockUser != userID {
		return errors.New("seat not locked by user")
	}

	collection := db.Client.Database("cinema").Collection("bookings")

	booking := bson.M{
		"seat_id": seatID,
		"user_id": userID,
		"status":  "BOOKED",
	}

	_, err = collection.InsertOne(context.Background(), booking)

	if err != nil {
		return err
	}

	redis.Client.Del(redis.Ctx, key)

	websocket.BroadcastSeatUpdate(seatID, "BOOKED")

	mq.PublishBookingSuccess(seatID, userID)
	LogEvent("BOOKING_SUCCESS", seatID)

	return nil
}

func GetBookings() ([]bson.M, error) {

	collection := db.Client.Database("cinema").Collection("bookings")

	cursor, err := collection.Find(context.Background(), bson.M{})

	if err != nil {
		return nil, err
	}

	var bookings []bson.M

	err = cursor.All(context.Background(), &bookings)

	if err != nil {
		return nil, err
	}

	return bookings, nil
}

package mq

import (
	"cinema-backend/redis"
	"encoding/json"
)

func PublishBookingSuccess(seatID string, userID string) {

	msg := map[string]string{
		"seat_id": seatID,
		"user_id": userID,
	}

	data, _ := json.Marshal(msg)

	redis.Client.Publish(redis.Ctx, "booking_success", data)
}

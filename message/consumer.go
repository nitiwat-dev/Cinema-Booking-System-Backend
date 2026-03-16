package mq

import (
	"cinema-backend/redis"
	"fmt"
)

func StartConsumer() {

	sub := redis.Client.Subscribe(redis.Ctx, "booking_success")

	ch := sub.Channel()

	for msg := range ch {

		fmt.Println("Booking Event:", msg.Payload)

	}
}

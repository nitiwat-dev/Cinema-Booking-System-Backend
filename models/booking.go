package models

type Booking struct {
	ID     string `json:"id" bson:"_id,omitempty"`
	UserID string `json:"user_id"`
	SeatID string `json:"seat_id"`
	Status string `json:"status"`
}

package routes

import (
	"cinema-backend/handlers"
	"cinema-backend/middleware"
	"cinema-backend/websocket"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(route *gin.Engine) {
	admin := route.Group("/admin")
	admin.Use(middleware.AdminOnly())
	admin.GET("/bookings", handlers.GetBookings)
	route.GET("/ping", handlers.Ping)
	route.GET("/seats", handlers.GetSeats)
	route.GET("/ws", websocket.HandleWS)

	route.POST("/lock-seat", handlers.LockSeat)
	route.POST("/confirm-booking", handlers.ConfirmBooking)
	route.POST("/debug/reset", handlers.ResetSystem)
}

package websocket

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var clients = make(map[*websocket.Conn]bool)

func HandleWS(c *gin.Context) {

	conn, _ := upgrader.Upgrade(c.Writer, c.Request, nil)

	clients[conn] = true
}

func BroadcastSeatUpdate(seatID string, status string) {

	msg := map[string]string{
		"seat":   seatID,
		"status": status,
	}

	for client := range clients {

		client.WriteJSON(msg)
	}
}

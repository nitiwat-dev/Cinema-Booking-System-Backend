package auth

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		token := c.GetHeader("Authorization")

		if token == "" {
			c.AbortWithStatusJSON(401, gin.H{"error": "missing token"})
			return
		}

		idToken := strings.Replace(token, "Bearer ", "", 1)

		client, _ := App.Auth(context.Background())

		tokenData, err := client.VerifyIDToken(context.Background(), idToken)

		if err != nil {
			c.AbortWithStatusJSON(401, gin.H{"error": "invalid token"})
			return
		}

		c.Set("user_id", tokenData.UID)

		c.Next()
	}
}

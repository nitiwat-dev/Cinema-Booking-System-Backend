package middleware

import "github.com/gin-gonic/gin"

func AdminOnly() gin.HandlerFunc {

	return func(c *gin.Context) {

		role := c.GetHeader("X-ROLE")

		if role != "ADMIN" {
			c.AbortWithStatusJSON(403, gin.H{
				"error": "admin only",
			})
			return
		}

		c.Next()
	}
}

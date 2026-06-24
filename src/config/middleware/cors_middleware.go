package middleware

import (
	"github.com/gin-gonic/gin"
)

// NewCorsMiddleware configura los headers CORS para permitir peticiones
// desde clientes Flutter, web o herramientas como Postman.
func NewCorsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

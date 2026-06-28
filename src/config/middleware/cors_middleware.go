package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// NewCorsMiddleware configura los headers CORS de forma segura usando gin-contrib/cors
func NewCorsMiddleware() gin.HandlerFunc {
	return cors.New(cors.Config{
		// CUIDADO: En producción reemplaza "*" por la lista de dominios frontend
		// ej: []string{"https://tudominio.com"}
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Accept",
			"Authorization",
			"X-Requested-With",
		},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour, // Evita preflights constantes
	})
}

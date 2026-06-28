package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

// PanicRecoveryMiddleware captura los pánicos y previene la finalización del proceso
func PanicRecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		// Logueo interno estricto. En un entorno real se integraría con Sentry/Datadog.
		log.Printf("[CRITICAL PANIC] Causa: %v\nStack trace:\n%s", recovered, string(debug.Stack()))

		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error":   "Internal Server Error",
			"message": "Ha ocurrido un error inesperado en el servidor. El incidente ha sido registrado.",
		})
	})
}

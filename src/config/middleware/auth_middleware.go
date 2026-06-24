package middleware

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"neurodrive/src/config/security"

	"github.com/gin-gonic/gin"
)

// Claves de contexto para los datos de la empresa autenticada.
const (
	ContextKeyEmpresaID = "empresaID"
	ContextKeyCorreo    = "correo"
	ContextKeyNombre    = "nombre"
)

var jwtService security.JWTService

// InitAuthMiddleware inicializa el servicio JWT. Debe llamarse una sola vez en main.
func InitAuthMiddleware() {
	jwtService = security.NewJWTService()
	log.Println("[Auth] Middleware de autenticación JWT inicializado")
}

// AuthMiddleware es el middleware global de seguridad.
// Valida el token JWT en el header "Authorization: Bearer <token>".
// Si es válido, inyecta el empresaID en el contexto de la petición.
// Retorna 401 si el token falta, tiene formato incorrecto o es inválido/expirado.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			log.Printf("[Auth] Token no proporcionado en: %s", c.Request.URL.Path)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "token no proporcionado",
				"code":  "MISSING_TOKEN",
			})
			c.Abort()
			return
		}

		// El token debe venir en formato "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "formato de token inválido. Usar: Bearer <token>",
				"code":  "INVALID_FORMAT",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Validar token y extraer claims
		claims, err := jwtService.ValidateToken(tokenString)
		if err != nil {
			log.Printf("[Auth] Token inválido: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": fmt.Sprintf("token inválido: %v", err),
				"code":  "INVALID_TOKEN",
			})
			c.Abort()
			return
		}

		// Inyectar datos de la empresa en el contexto
		c.Set(ContextKeyEmpresaID, claims.EmpresaID)
		c.Set(ContextKeyCorreo, claims.Correo)
		c.Set(ContextKeyNombre, claims.Nombre)

		log.Printf("[Auth] Empresa ID=%d autenticada correctamente", claims.EmpresaID)
		c.Next()
	}
}

// GetEmpresaIDFromContext extrae el ID de la empresa del contexto de Gin.
// Retorna 0 si no se encuentra (indica que el middleware no fue aplicado).
func GetEmpresaIDFromContext(c *gin.Context) int32 {
	val, exists := c.Get(ContextKeyEmpresaID)
	if !exists {
		return 0
	}
	id, ok := val.(int32)
	if !ok {
		return 0
	}
	return id
}

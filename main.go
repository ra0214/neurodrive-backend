package main

import (
	"log"
	"net/http"
	"time"

	asignacionInfra "neurodrive/src/asignacionturno/infraestructure"
	choferInfra "neurodrive/src/chofer/infraestructure"
	"neurodrive/src/config/middleware"
	dispositivoInfra "neurodrive/src/dispositivo/infraestructure"
	empresaInfra "neurodrive/src/empresa/infraestructure"
	familiarInfra "neurodrive/src/familiar/infraestructure"
	feedbackInfra "neurodrive/src/feedback/infraestructure"
	logAlertasInfra "neurodrive/src/logalertas/infraestructure"
	vehiculoInfra "neurodrive/src/vehiculo/infraestructure"

	"github.com/gin-gonic/gin"
)

func main() {
	// Poner GIN en modo release deshabilita logs debug innecesarios en producción
	gin.SetMode(gin.ReleaseMode)

	// 1. Inicializar el servicio JWT para el middleware
	middleware.InitAuthMiddleware()

	// 2. Crear el motor de enrutamiento Gin vacío para inyectar nuestro propio Recovery
	r := gin.New()

	// 3. Aplicar middlewares globales de seguridad (EL ORDEN IMPORTA)
	r.Use(middleware.PanicRecoveryMiddleware())             // 1ro: Asegurar recuperación de errores
	r.Use(gin.Logger())                                     // 2do: Logging básico de accesos
	r.Use(middleware.NewCorsMiddleware())                   // 3ro: Reglas de CORS
	r.Use(middleware.GeneralRateLimiter.LimitMiddleware())  // 4to: Rate Limiter general para toda la API

	// 4. Registrar módulos (cada uno inyecta sus propias dependencias)
	empresaInfra.Init(r)
	vehiculoInfra.Init(r)
	dispositivoInfra.Init(r)
	choferInfra.Init(r)
	asignacionInfra.Init(r)
	logAlertasInfra.Init(r)
	familiarInfra.Init(r)
	feedbackInfra.Init(r)

	// 5. Configurar el servidor HTTP nativo para prevenir Slowloris
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           r,
		ReadHeaderTimeout: 3 * time.Second,   // Mitiga Slowloris en headers
		ReadTimeout:       10 * time.Second,  // Tiempo máx lectura payload completo
		WriteTimeout:      15 * time.Second,  // Tiempo máx para responder
		IdleTimeout:       120 * time.Second, // Mantiene vivos sockets TCP inactivos
	}

	log.Println("🚀 Servidor NeuroDrive blindado iniciado en http://localhost:8080")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Error crítico al iniciar el servidor: %v", err)
	}
}

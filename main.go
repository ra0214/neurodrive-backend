package main

import (
	"log"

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
	// 1. Inicializar el servicio JWT para el middleware
	middleware.InitAuthMiddleware()

	// 2. Crear el motor de enrutamiento Gin
	r := gin.Default()

	// 3. Aplicar CORS global
	r.Use(middleware.NewCorsMiddleware())

	// 4. Registrar módulos (cada uno inyecta sus propias dependencias)
	empresaInfra.Init(r)
	vehiculoInfra.Init(r)
	dispositivoInfra.Init(r)
	choferInfra.Init(r)
	asignacionInfra.Init(r)
	logAlertasInfra.Init(r)
	familiarInfra.Init(r)
	feedbackInfra.Init(r)

	// 5. Iniciar el servidor HTTP
	log.Println("🚀 Servidor NeuroDrive iniciado en http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}

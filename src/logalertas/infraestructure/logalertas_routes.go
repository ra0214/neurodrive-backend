package infraestructure

import (
	"neurodrive/src/config/middleware"
	"neurodrive/src/logalertas/application"
	"neurodrive/src/logalertas/domain"

	"github.com/gin-gonic/gin"
)

// SetupRouter inyecta dependencias y registra las rutas del módulo LogAlertas.
func SetupRouter(repo domain.ILogAlertas, r *gin.Engine) {
	// Inicialización de casos de uso
	createUC := application.NewCreateLog(repo)
	viewUC := application.NewViewLogs(repo)
	getByChoferUC := application.NewGetLogsByChofer(repo)

	// Inicialización de controladores
	createCtrl := NewCreateLogController(createUC)
	viewCtrl := NewViewLogsController(viewUC)
	getByChoferCtrl := NewGetLogsByChoferController(getByChoferUC)

	// POST es el endpoint de ingesta de telemetría MQTT (protegido por JWT)
	r.POST("/log-alertas", middleware.AuthMiddleware(), createCtrl.Execute)

	// Rutas de consulta protegidas para el dashboard B2B
	r.GET("/log-alertas", middleware.AuthMiddleware(), viewCtrl.Execute)
	r.GET("/log-alertas/chofer/:idChofer", middleware.AuthMiddleware(), getByChoferCtrl.Execute)
}

// Init es el punto de entrada del módulo, llamado desde main.go.
func Init(r *gin.Engine) {
	repo := NewPostgreSQL()
	SetupRouter(repo, r)
}

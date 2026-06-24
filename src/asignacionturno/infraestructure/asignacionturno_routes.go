package infraestructure

import (
	"neurodrive/src/asignacionturno/application"
	"neurodrive/src/asignacionturno/domain"
	"neurodrive/src/config/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter inyecta dependencias y registra las rutas del módulo AsignacionTurno.
func SetupRouter(repo domain.IAsignacionTurno, r *gin.Engine) {
	// Inicialización de casos de uso
	createUC := application.NewCreateAsignacion(repo)
	viewUC := application.NewViewAsignaciones(repo)
	getByIDUC := application.NewGetAsignacionByID(repo)
	getByChoferUC := application.NewGetAsignacionesByChofer(repo)
	updateUC := application.NewUpdateAsignacion(repo)
	deleteUC := application.NewDeleteAsignacion(repo)

	// Inicialización de controladores
	createCtrl := NewCreateAsignacionController(createUC)
	viewCtrl := NewViewAsignacionesController(viewUC)
	getByIDCtrl := NewGetAsignacionByIDController(getByIDUC)
	getByChoferCtrl := NewGetAsignacionesByChoferController(getByChoferUC)
	updateCtrl := NewUpdateAsignacionController(updateUC)
	deleteCtrl := NewDeleteAsignacionController(deleteUC)

	// Rutas protegidas (requieren JWT de la Empresa)
	r.POST("/asignaciones-turno", middleware.AuthMiddleware(), createCtrl.Execute)
	r.PUT("/asignaciones-turno/:id", middleware.AuthMiddleware(), updateCtrl.Execute)
	r.DELETE("/asignaciones-turno/:id", middleware.AuthMiddleware(), deleteCtrl.Execute)

	// Rutas de consulta (protegidas también para B2B)
	r.GET("/asignaciones-turno", middleware.AuthMiddleware(), viewCtrl.Execute)
	r.GET("/asignaciones-turno/:id", middleware.AuthMiddleware(), getByIDCtrl.Execute)
	r.GET("/asignaciones-turno/chofer/:idChofer", middleware.AuthMiddleware(), getByChoferCtrl.Execute)
}

// Init es el punto de entrada del módulo, llamado desde main.go.
func Init(r *gin.Engine) {
	repo := NewPostgreSQL()
	SetupRouter(repo, r)
}

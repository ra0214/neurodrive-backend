package infraestructure

import (
	"neurodrive/src/chofer/application"
	"neurodrive/src/chofer/domain"
	"neurodrive/src/config/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRouter inyecta dependencias y registra las rutas del módulo Chofer.
func SetupRouter(repo domain.IChofer, r *gin.Engine) {
	// Inicialización de casos de uso
	createUC := application.NewCreateChofer(repo)
	viewUC := application.NewViewChoferes(repo)
	getByIDUC := application.NewGetChoferByID(repo)
	updateUC := application.NewUpdateChofer(repo)
	deleteUC := application.NewDeleteChofer(repo)

	// Inicialización de controladores
	createCtrl := NewCreateChoferController(createUC)
	viewCtrl := NewViewChoferesController(viewUC)
	getByIDCtrl := NewGetChoferByIDController(getByIDUC)
	updateCtrl := NewUpdateChoferController(updateUC)
	deleteCtrl := NewDeleteChoferController(deleteUC)

	// Rutas protegidas (requieren JWT válido de la Empresa)
	r.POST("/choferes", middleware.AuthMiddleware(), createCtrl.Execute)
	r.GET("/choferes", middleware.AuthMiddleware(), viewCtrl.Execute)
	r.GET("/choferes/:id", middleware.AuthMiddleware(), getByIDCtrl.Execute)
	r.PUT("/choferes/:id", middleware.AuthMiddleware(), updateCtrl.Execute)
	r.DELETE("/choferes/:id", middleware.AuthMiddleware(), deleteCtrl.Execute)
}

// Init es el punto de entrada del módulo, llamado desde main.go.
func Init(r *gin.Engine) {
	repo := NewPostgreSQL()
	SetupRouter(repo, r)
}

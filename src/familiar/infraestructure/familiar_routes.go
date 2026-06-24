package infraestructure

import (
	"neurodrive/src/config/middleware"
	"neurodrive/src/familiar/application"
	"neurodrive/src/familiar/domain"

	"github.com/gin-gonic/gin"
)

// SetupRouter inyecta dependencias y registra las rutas del módulo Familiar.
func SetupRouter(repo domain.IFamiliar, r *gin.Engine) {
	// Inicialización de casos de uso
	createUC := application.NewCreateFamiliar(repo)
	getByChoferUC := application.NewGetFamiliaresByChofer(repo)
	deleteUC := application.NewDeleteFamiliar(repo)

	// Inicialización de controladores
	createCtrl := NewCreateFamiliarController(createUC)
	getByChoferCtrl := NewGetFamiliaresByChoferController(getByChoferUC)
	deleteCtrl := NewDeleteFamiliarController(deleteUC)

	// Rutas protegidas (requieren JWT válido)
	r.POST("/familiares", middleware.AuthMiddleware(), createCtrl.Execute)
	r.GET("/familiares/chofer/:idChofer", middleware.AuthMiddleware(), getByChoferCtrl.Execute)
	r.DELETE("/familiares/:id", middleware.AuthMiddleware(), deleteCtrl.Execute)
}

// Init es el punto de entrada del módulo, llamado desde main.go.
func Init(r *gin.Engine) {
	repo := NewPostgreSQL()
	SetupRouter(repo, r)
}

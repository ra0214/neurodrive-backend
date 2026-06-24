package infraestructure

import (
	"neurodrive/src/config/middleware"
	"neurodrive/src/feedback/application"
	"neurodrive/src/feedback/domain"

	"github.com/gin-gonic/gin"
)

// SetupRouter inyecta dependencias y registra las rutas del módulo Feedback.
func SetupRouter(repo domain.IFeedback, r *gin.Engine) {
	// Inicialización de casos de uso
	createUC := application.NewCreateFeedback(repo)
	viewUC := application.NewViewFeedback(repo)

	// Inicialización de controladores
	createCtrl := NewCreateFeedbackController(createUC)
	viewCtrl := NewViewFeedbackController(viewUC)

	// POST requiere JWT (la empresa valida que el chofer es de su flotilla)
	r.POST("/feedback", middleware.AuthMiddleware(), createCtrl.Execute)

	// GET es público para lectura de reseñas comunitarias
	r.GET("/feedback", viewCtrl.Execute)
}

// Init es el punto de entrada del módulo, llamado desde main.go.
func Init(r *gin.Engine) {
	repo := NewPostgreSQL()
	SetupRouter(repo, r)
}

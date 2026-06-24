package infraestructure

import (
	"log"
	"net/http"

	"neurodrive/src/feedback/application"

	"github.com/gin-gonic/gin"
)

// ViewFeedbackController maneja GET de todas las reseñas comunitarias.
type ViewFeedbackController struct {
	useCase *application.ViewFeedback
}

func NewViewFeedbackController(useCase *application.ViewFeedback) *ViewFeedbackController {
	return &ViewFeedbackController{useCase: useCase}
}

// Execute maneja GET /feedback
// - Retorna 200 OK con la lista de reseñas ordenadas por fecha descendente
// - Retorna 500 si hay error en la BD
func (ctrl *ViewFeedbackController) Execute(c *gin.Context) {
	feedback, err := ctrl.useCase.Execute()
	if err != nil {
		log.Printf("[ViewFeedback] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener feedback"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"feedback": feedback,
		"total":    len(feedback),
	})
}

package infraestructure

import (
	"log"
	"net/http"

	"neurodrive/src/asignacionturno/application"

	"github.com/gin-gonic/gin"
)

// ViewAsignacionesController maneja GET de todos los turnos.
type ViewAsignacionesController struct {
	useCase *application.ViewAsignaciones
}

func NewViewAsignacionesController(useCase *application.ViewAsignaciones) *ViewAsignacionesController {
	return &ViewAsignacionesController{useCase: useCase}
}

// Execute maneja GET /asignaciones-turno
// - Retorna 200 OK con la lista de asignaciones
// - Retorna 500 si hay error en la BD
func (ctrl *ViewAsignacionesController) Execute(c *gin.Context) {
	asignaciones, err := ctrl.useCase.Execute()
	if err != nil {
		log.Printf("[ViewAsignaciones] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener asignaciones de turno"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"asignaciones": asignaciones,
		"total":        len(asignaciones),
	})
}

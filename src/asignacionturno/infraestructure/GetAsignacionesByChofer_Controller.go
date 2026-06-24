package infraestructure

import (
	"log"
	"net/http"
	"strconv"

	"neurodrive/src/asignacionturno/application"

	"github.com/gin-gonic/gin"
)

// GetAsignacionesByChoferController maneja GET /asignaciones-turno/chofer/:idChofer
type GetAsignacionesByChoferController struct {
	useCase *application.GetAsignacionesByChofer
}

func NewGetAsignacionesByChoferController(useCase *application.GetAsignacionesByChofer) *GetAsignacionesByChoferController {
	return &GetAsignacionesByChoferController{useCase: useCase}
}

// Execute maneja GET /asignaciones-turno/chofer/:idChofer
// Devuelve el historial completo de turnos de un chofer (útil para K-Means).
// - Retorna 200 OK con la lista de asignaciones del chofer
// - Retorna 400 Bad Request si el ID no es válido
func (ctrl *GetAsignacionesByChoferController) Execute(c *gin.Context) {
	idStr := c.Param("idChofer")
	idChofer, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "idChofer inválido"})
		return
	}

	asignaciones, err := ctrl.useCase.Execute(int32(idChofer))
	if err != nil {
		log.Printf("[GetAsignacionesByChofer] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id_chofer":    idChofer,
		"asignaciones": asignaciones,
		"total":        len(asignaciones),
	})
}

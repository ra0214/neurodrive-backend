package infraestructure

import (
	"log"
	"net/http"
	"strconv"

	"neurodrive/src/logalertas/application"

	"github.com/gin-gonic/gin"
)

// GetLogsByChoferController maneja la consulta de logs por ID de chofer.
type GetLogsByChoferController struct {
	useCase *application.GetLogsByChofer
}

func NewGetLogsByChoferController(useCase *application.GetLogsByChofer) *GetLogsByChoferController {
	return &GetLogsByChoferController{useCase: useCase}
}

// Execute maneja GET /log-alertas/chofer/:idChofer
// - Retorna 200 OK con los eventos de fatiga del chofer
// - Retorna 400 si el ID no es válido
// - Retorna 500 si hay error en la BD
func (ctrl *GetLogsByChoferController) Execute(c *gin.Context) {
	idStr := c.Param("idChofer")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "idChofer inválido"})
		return
	}

	logs, err := ctrl.useCase.Execute(int32(id))
	if err != nil {
		log.Printf("[GetLogsByChofer] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id_chofer": int32(id),
		"logs":      logs,
		"total":     len(logs),
	})
}

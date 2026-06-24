package infraestructure

import (
	"log"
	"net/http"

	"neurodrive/src/logalertas/application"

	"github.com/gin-gonic/gin"
)

// ViewLogsController maneja GET de todos los logs de alerta.
type ViewLogsController struct {
	useCase *application.ViewLogs
}

func NewViewLogsController(useCase *application.ViewLogs) *ViewLogsController {
	return &ViewLogsController{useCase: useCase}
}

// Execute maneja GET /log-alertas
// - Retorna 200 OK con la lista completa de eventos de telemetría
// - Retorna 500 si hay error en la BD
func (ctrl *ViewLogsController) Execute(c *gin.Context) {
	logs, err := ctrl.useCase.Execute()
	if err != nil {
		log.Printf("[ViewLogs] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener logs de alerta"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"logs":  logs,
		"total": len(logs),
	})
}

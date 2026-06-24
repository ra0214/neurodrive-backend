package infraestructure

import (
	"log"
	"net/http"
	"strconv"

	"neurodrive/src/asignacionturno/application"

	"github.com/gin-gonic/gin"
)

// GetAsignacionByIDController maneja GET /asignaciones-turno/:id
type GetAsignacionByIDController struct {
	useCase *application.GetAsignacionByID
}

func NewGetAsignacionByIDController(useCase *application.GetAsignacionByID) *GetAsignacionByIDController {
	return &GetAsignacionByIDController{useCase: useCase}
}

// Execute maneja GET /asignaciones-turno/:id
// - Retorna 200 OK con la asignación encontrada
// - Retorna 400 Bad Request si el ID no es un número válido
// - Retorna 404 Not Found si no existe la asignación
func (ctrl *GetAsignacionByIDController) Execute(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido, debe ser un número entero"})
		return
	}

	asignacion, err := ctrl.useCase.Execute(int32(id))
	if err != nil {
		log.Printf("[GetAsignacionByID] Error: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, asignacion)
}

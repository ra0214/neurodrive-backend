package infraestructure

import (
	"log"
	"net/http"
	"strconv"

	"neurodrive/src/asignacionturno/application"
	"neurodrive/src/config/middleware"

	"github.com/gin-gonic/gin"
)

// DeleteAsignacionController maneja las peticiones HTTP de eliminación de turnos.
type DeleteAsignacionController struct {
	useCase *application.DeleteAsignacion
}

func NewDeleteAsignacionController(useCase *application.DeleteAsignacion) *DeleteAsignacionController {
	return &DeleteAsignacionController{useCase: useCase}
}

// Execute maneja DELETE /asignaciones-turno/:id (ruta protegida con JWT)
// - Retorna 200 OK si la eliminación fue exitosa
// - Retorna 400 si el ID es inválido
// - Retorna 401 si no hay token JWT
// - Retorna 500 si hay error en la BD
func (ctrl *DeleteAsignacionController) Execute(c *gin.Context) {
	empresaID := middleware.GetEmpresaIDFromContext(c)
	if empresaID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "empresa no autenticada"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	if err := ctrl.useCase.Execute(int32(id)); err != nil {
		log.Printf("[DeleteAsignacion] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "error al eliminar asignación",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "asignación de turno eliminada correctamente"})
}

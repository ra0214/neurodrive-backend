package infraestructure

import (
	"log"
	"net/http"
	"strconv"

	"neurodrive/src/chofer/application"
	"neurodrive/src/config/middleware"

	"github.com/gin-gonic/gin"
)

// DeleteChoferController maneja las peticiones HTTP de eliminación de choferes.
type DeleteChoferController struct {
	useCase *application.DeleteChofer
}

func NewDeleteChoferController(useCase *application.DeleteChofer) *DeleteChoferController {
	return &DeleteChoferController{useCase: useCase}
}

// Execute maneja DELETE /choferes/:id (ruta protegida con JWT)
// - Retorna 200 OK si la eliminación fue exitosa
// - Retorna 400 si el ID no es válido
// - Retorna 401 si no hay token JWT
// - Retorna 500 si hay error en la BD
func (ctrl *DeleteChoferController) Execute(c *gin.Context) {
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
		log.Printf("[DeleteChofer] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "error al eliminar chofer",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "chofer eliminado correctamente"})
}

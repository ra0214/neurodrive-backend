package infraestructure

import (
	"log"
	"net/http"
	"strconv"

	"neurodrive/src/config/middleware"
	"neurodrive/src/familiar/application"

	"github.com/gin-gonic/gin"
)

// DeleteFamiliarController maneja la eliminación de contactos de emergencia.
type DeleteFamiliarController struct {
	useCase *application.DeleteFamiliar
}

func NewDeleteFamiliarController(useCase *application.DeleteFamiliar) *DeleteFamiliarController {
	return &DeleteFamiliarController{useCase: useCase}
}

// Execute maneja DELETE /familiares/:id (ruta protegida con JWT)
// - Retorna 200 OK si la eliminación fue exitosa
// - Retorna 400 si el ID no es válido
// - Retorna 401 si no hay token JWT
// - Retorna 500 si hay error en la BD
func (ctrl *DeleteFamiliarController) Execute(c *gin.Context) {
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
		log.Printf("[DeleteFamiliar] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "error al eliminar familiar",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "familiar eliminado correctamente"})
}

package infraestructure

import (
	"log"
	"net/http"
	"strconv"

	"neurodrive/src/chofer/application"
	"neurodrive/src/config/middleware"

	"github.com/gin-gonic/gin"
)

// UpdateChoferController maneja las peticiones HTTP de edición de choferes.
type UpdateChoferController struct {
	useCase *application.UpdateChofer
}

func NewUpdateChoferController(useCase *application.UpdateChofer) *UpdateChoferController {
	return &UpdateChoferController{useCase: useCase}
}

// UpdateChoferRequestBody define el JSON esperado para actualizar un chofer.
type UpdateChoferRequestBody struct {
	Nombre         string `json:"nombre"          binding:"required"`
	Apellidos      string `json:"apellidos"       binding:"required"`
	NumeroLicencia string `json:"numero_licencia" binding:"required"`
	Telefono       string `json:"telefono"`
	Estatus        string `json:"estatus" binding:"required"`
}

// Execute maneja PUT /choferes/:id (ruta protegida con JWT)
// - Retorna 200 OK si la actualización fue exitosa
// - Retorna 400 si el ID o el JSON son inválidos
// - Retorna 401 si no hay token JWT
// - Retorna 500 si hay error en la BD
func (ctrl *UpdateChoferController) Execute(c *gin.Context) {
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

	var body UpdateChoferRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		log.Printf("[UpdateChofer] JSON inválido: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "datos de entrada inválidos",
			"details": err.Error(),
		})
		return
	}

	if err := ctrl.useCase.Execute(int32(id), body.Nombre, body.Apellidos, body.NumeroLicencia, body.Telefono, body.Estatus); err != nil {
		log.Printf("[UpdateChofer] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "error al actualizar chofer",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "chofer actualizado correctamente"})
}

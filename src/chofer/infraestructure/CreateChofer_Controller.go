package infraestructure

import (
	"log"
	"net/http"

	"neurodrive/src/chofer/application"
	"neurodrive/src/config/middleware"

	"github.com/gin-gonic/gin"
)

// CreateChoferController maneja las peticiones HTTP de registro de choferes.
type CreateChoferController struct {
	useCase *application.CreateChofer
}

func NewCreateChoferController(useCase *application.CreateChofer) *CreateChoferController {
	return &CreateChoferController{useCase: useCase}
}

// CreateChoferRequestBody define el JSON esperado para crear un chofer.
type CreateChoferRequestBody struct {
	Nombre         string `json:"nombre"          binding:"required"`
	Apellidos      string `json:"apellidos"       binding:"required"`
	NumeroLicencia string `json:"numero_licencia" binding:"required"`
	Telefono       string `json:"telefono"`
	Estatus        string `json:"estatus"`
}

// Execute maneja POST /choferes
// Requiere JWT válido. El id_empresa se extrae del token automáticamente.
// - Retorna 201 Created con el ID del chofer creado
// - Retorna 400 si el JSON es inválido
// - Retorna 401 si no hay token JWT válido
// - Retorna 500 si hay error en la BD
func (ctrl *CreateChoferController) Execute(c *gin.Context) {
	empresaID := middleware.GetEmpresaIDFromContext(c)
	if empresaID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "empresa no autenticada"})
		return
	}

	var body CreateChoferRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		log.Printf("[CreateChofer] JSON inválido: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "datos de entrada inválidos",
			"details": err.Error(),
		})
		return
	}

	id, err := ctrl.useCase.Execute(empresaID, body.Nombre, body.Apellidos, body.NumeroLicencia, body.Telefono, body.Estatus)
	if err != nil {
		log.Printf("[CreateChofer] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "error al registrar chofer",
			"details": err.Error(),
		})
		return
	}

	log.Printf("[CreateChofer] Chofer creado ID=%d por Empresa ID=%d", id, empresaID)
	c.JSON(http.StatusCreated, gin.H{
		"message":   "chofer registrado correctamente",
		"chofer_id": id,
	})
}

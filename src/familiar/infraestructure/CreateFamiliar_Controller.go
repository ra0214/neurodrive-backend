package infraestructure

import (
	"log"
	"net/http"

	"neurodrive/src/config/middleware"
	"neurodrive/src/familiar/application"

	"github.com/gin-gonic/gin"
)

// CreateFamiliarController maneja el registro de contactos de emergencia.
type CreateFamiliarController struct {
	useCase *application.CreateFamiliar
}

func NewCreateFamiliarController(useCase *application.CreateFamiliar) *CreateFamiliarController {
	return &CreateFamiliarController{useCase: useCase}
}

// CreateFamiliarRequestBody define el JSON esperado para registrar un familiar.
type CreateFamiliarRequestBody struct {
	IDChofer           int32  `json:"id_chofer"            binding:"required"`
	Nombre             string `json:"nombre"               binding:"required"`
	TelefonoEmergencia string `json:"telefono_emergencia"  binding:"required"`
	TokenFirebasePush  string `json:"token_firebase_push"`
}

// Execute maneja POST /familiares
// - Retorna 201 Created con el ID del familiar registrado
// - Retorna 400 si los datos son inválidos
// - Retorna 401 si no hay token JWT
func (ctrl *CreateFamiliarController) Execute(c *gin.Context) {
	empresaID := middleware.GetEmpresaIDFromContext(c)
	if empresaID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "empresa no autenticada"})
		return
	}

	var body CreateFamiliarRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		log.Printf("[CreateFamiliar] JSON inválido: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "datos de entrada inválidos",
			"details": err.Error(),
		})
		return
	}

	id, err := ctrl.useCase.Execute(body.IDChofer, body.Nombre, body.TelefonoEmergencia, body.TokenFirebasePush)
	if err != nil {
		log.Printf("[CreateFamiliar] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "error al registrar familiar",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "familiar registrado correctamente",
		"familiar_id": id,
	})
}

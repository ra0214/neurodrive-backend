package infraestructure

import (
	"log"
	"net/http"
	"time"

	"neurodrive/src/config/middleware"
	"neurodrive/src/feedback/application"

	"github.com/gin-gonic/gin"
)

// CreateFeedbackController maneja el registro de reseñas comunitarias.
type CreateFeedbackController struct {
	useCase *application.CreateFeedback
}

func NewCreateFeedbackController(useCase *application.CreateFeedback) *CreateFeedbackController {
	return &CreateFeedbackController{useCase: useCase}
}

// CreateFeedbackRequestBody define el JSON esperado para registrar una reseña.
type CreateFeedbackRequestBody struct {
	IDChofer             int32  `json:"id_chofer"              binding:"required"`
	CalificacionEstrellas int32 `json:"calificacion_estrellas" binding:"required,min=1,max=5"`
	Comentario           string `json:"comentario"`
	Fecha                string `json:"fecha"` // Opcional: "YYYY-MM-DD", si vacío usa NOW()
}

// Execute maneja POST /feedback
// - Retorna 201 Created con el ID de la reseña registrada
// - Retorna 400 si los datos son inválidos (ej. calificacion fuera de 1-5)
// - Retorna 401 si no hay token JWT
// - Retorna 500 si hay error en la BD
func (ctrl *CreateFeedbackController) Execute(c *gin.Context) {
	empresaID := middleware.GetEmpresaIDFromContext(c)
	if empresaID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "empresa no autenticada"})
		return
	}

	var body CreateFeedbackRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		log.Printf("[CreateFeedback] JSON inválido: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "datos de entrada inválidos",
			"details": err.Error(),
		})
		return
	}

	// Parsear fecha opcional
	var fecha time.Time
	if body.Fecha != "" {
		parsed, err := time.Parse("2006-01-02", body.Fecha)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "formato de fecha inválido. Usar: YYYY-MM-DD"})
			return
		}
		fecha = parsed
	}

	id, err := ctrl.useCase.Execute(body.IDChofer, body.CalificacionEstrellas, body.Comentario, fecha)
	if err != nil {
		log.Printf("[CreateFeedback] Error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "error al registrar feedback",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "feedback registrado correctamente",
		"feedback_id": id,
	})
}

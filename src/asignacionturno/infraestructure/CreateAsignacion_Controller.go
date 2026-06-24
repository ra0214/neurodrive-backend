package infraestructure

import (
	"log"
	"net/http"
	"time"

	"neurodrive/src/asignacionturno/application"
	"neurodrive/src/config/middleware"

	"github.com/gin-gonic/gin"
)

// CreateAsignacionController maneja las peticiones HTTP de creación de turnos.
type CreateAsignacionController struct {
	useCase *application.CreateAsignacion
}

func NewCreateAsignacionController(useCase *application.CreateAsignacion) *CreateAsignacionController {
	return &CreateAsignacionController{useCase: useCase}
}

// CreateAsignacionRequestBody define el JSON esperado para crear un turno.
type CreateAsignacionRequestBody struct {
	IDChofer        int32  `json:"id_chofer"         binding:"required"`
	IDVehiculo      int32  `json:"id_vehiculo"       binding:"required"`
	FechaAsignacion string `json:"fecha_asignacion"  binding:"required"` // Formato: "2006-01-02"
	HoraEntrada     string `json:"hora_entrada"      binding:"required"` // Formato: "HH:MM"
	HoraSalida      string `json:"hora_salida"       binding:"required"` // Formato: "HH:MM"
}

// Execute maneja POST /asignaciones-turno
// Requiere JWT válido (AuthMiddleware). La empresa dueña queda implícita en el token.
// - Retorna 201 Created con el ID de la asignación creada
// - Retorna 400 Bad Request si el JSON es inválido o la fecha tiene mal formato
// - Retorna 401 Unauthorized si no hay token JWT
func (ctrl *CreateAsignacionController) Execute(c *gin.Context) {
	// Verificar que hay una empresa autenticada
	empresaID := middleware.GetEmpresaIDFromContext(c)
	if empresaID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "empresa no autenticada"})
		return
	}

	var body CreateAsignacionRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		log.Printf("[CreateAsignacion] JSON inválido: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "datos de entrada inválidos",
			"details": err.Error(),
		})
		return
	}

	// Parsear la fecha desde string ISO 8601 a time.Time
	fecha, err := time.Parse("2006-01-02", body.FechaAsignacion)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "formato de fecha inválido. Usar: YYYY-MM-DD",
			"details": err.Error(),
		})
		return
	}

	id, err := ctrl.useCase.Execute(body.IDChofer, body.IDVehiculo, fecha, body.HoraEntrada, body.HoraSalida)
	if err != nil {
		log.Printf("[CreateAsignacion] Error al crear turno: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "error al crear asignación de turno",
			"details": err.Error(),
		})
		return
	}

	log.Printf("[CreateAsignacion] Turno creado ID=%d por Empresa ID=%d", id, empresaID)
	c.JSON(http.StatusCreated, gin.H{
		"message":       "asignación de turno creada correctamente",
		"asignacion_id": id,
	})
}

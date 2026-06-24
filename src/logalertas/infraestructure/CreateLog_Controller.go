package infraestructure

import (
	"log"
	"net/http"
	"time"

	"neurodrive/src/logalertas/application"
	"neurodrive/src/logalertas/domain"

	"github.com/gin-gonic/gin"
)

// CreateLogController maneja las peticiones HTTP de ingesta de telemetría MQTT.
// Este endpoint es consumido por el gateway MQTT que recibe datos del ESP32.
type CreateLogController struct {
	useCase *application.CreateLog
}

func NewCreateLogController(useCase *application.CreateLog) *CreateLogController {
	return &CreateLogController{useCase: useCase}
}

// CreateLogRequestBody define el JSON esperado para registrar un evento de fatiga.
type CreateLogRequestBody struct {
	IDDispositivo      int32  `json:"id_dispositivo"       binding:"required"`
	IDChofer           int32  `json:"id_chofer"            binding:"required"`
	FechaHora          string `json:"fecha_hora"`          // Opcional: ISO 8601, si vacío usa NOW()
	NivelFatiga        string `json:"nivel_fatiga"         binding:"required"` // "Verde" | "Amarillo" | "Rojo"
	DuracionParpadeoMs int32  `json:"duracion_parpadeo_ms" binding:"required"`
}

// Execute maneja POST /log-alertas
// - Retorna 201 Created con el ID del log creado
// - Retorna 400 si los datos son inválidos o nivel_fatiga no es válido
// - Retorna 401 si no hay token JWT
// - Retorna 500 si hay error en la BD
func (ctrl *CreateLogController) Execute(c *gin.Context) {
	var body CreateLogRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		log.Printf("[CreateLog] JSON inválido: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "datos de entrada inválidos",
			"details": err.Error(),
		})
		return
	}

	// Parsear fecha opcional
	var fechaHora time.Time
	if body.FechaHora != "" {
		parsed, err := time.Parse(time.RFC3339, body.FechaHora)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "formato de fecha_hora inválido. Usar ISO 8601: 2006-01-02T15:04:05Z",
			})
			return
		}
		fechaHora = parsed
	}

	id, err := ctrl.useCase.Execute(
		body.IDDispositivo,
		body.IDChofer,
		fechaHora,
		domain.NivelFatiga(body.NivelFatiga),
		body.DuracionParpadeoMs,
	)
	if err != nil {
		log.Printf("[CreateLog] Error: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "error al registrar log de alerta",
			"details": err.Error(),
		})
		return
	}

	log.Printf("[CreateLog] Log creado ID=%d, Dispositivo=%d, Nivel=%s", id, body.IDDispositivo, body.NivelFatiga)
	c.JSON(http.StatusCreated, gin.H{
		"message": "log de alerta registrado correctamente",
		"log_id":  id,
	})
}

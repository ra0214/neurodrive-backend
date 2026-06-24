package infraestructure

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"neurodrive/src/asignacionturno/application"
	"neurodrive/src/config/middleware"

	"github.com/gin-gonic/gin"
)

// UpdateAsignacionController maneja las peticiones HTTP de edición de turnos.
type UpdateAsignacionController struct {
	useCase *application.UpdateAsignacion
}

func NewUpdateAsignacionController(useCase *application.UpdateAsignacion) *UpdateAsignacionController {
	return &UpdateAsignacionController{useCase: useCase}
}

// UpdateAsignacionRequestBody define el JSON esperado para actualizar un turno.
type UpdateAsignacionRequestBody struct {
	IDChofer        int32  `json:"id_chofer"         binding:"required"`
	IDVehiculo      int32  `json:"id_vehiculo"       binding:"required"`
	FechaAsignacion string `json:"fecha_asignacion"  binding:"required"`
	HoraEntrada     string `json:"hora_entrada"      binding:"required"`
	HoraSalida      string `json:"hora_salida"       binding:"required"`
}

// Execute maneja PUT /asignaciones-turno/:id (ruta protegida con JWT)
// - Retorna 200 OK si la actualización fue exitosa
// - Retorna 400 si el ID o el JSON son inválidos
// - Retorna 401 si no hay token JWT
// - Retorna 500 si hay error en la BD
func (ctrl *UpdateAsignacionController) Execute(c *gin.Context) {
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

	var body UpdateAsignacionRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		log.Printf("[UpdateAsignacion] JSON inválido: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "datos de entrada inválidos",
			"details": err.Error(),
		})
		return
	}

	fecha, err := time.Parse("2006-01-02", body.FechaAsignacion)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "formato de fecha inválido. Usar: YYYY-MM-DD"})
		return
	}

	if err := ctrl.useCase.Execute(int32(id), body.IDChofer, body.IDVehiculo, fecha, body.HoraEntrada, body.HoraSalida); err != nil {
		log.Printf("[UpdateAsignacion] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "error al actualizar asignación",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "asignación de turno actualizada correctamente"})
}

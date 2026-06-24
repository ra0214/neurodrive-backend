package infraestructure

import (
	"log"
	"net/http"
	"strconv"

	"neurodrive/src/familiar/application"

	"github.com/gin-gonic/gin"
)

// GetFamiliaresByChoferController maneja la consulta de familiares por chofer.
type GetFamiliaresByChoferController struct {
	useCase *application.GetFamiliaresByChofer
}

func NewGetFamiliaresByChoferController(useCase *application.GetFamiliaresByChofer) *GetFamiliaresByChoferController {
	return &GetFamiliaresByChoferController{useCase: useCase}
}

// Execute maneja GET /familiares/chofer/:idChofer
// - Retorna 200 OK con los contactos de emergencia del chofer
// - Retorna 400 si el ID no es válido
// - Retorna 500 si hay error en la BD
func (ctrl *GetFamiliaresByChoferController) Execute(c *gin.Context) {
	idStr := c.Param("idChofer")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "idChofer inválido"})
		return
	}

	familiares, err := ctrl.useCase.Execute(int32(id))
	if err != nil {
		log.Printf("[GetFamiliaresByChofer] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id_chofer":  int32(id),
		"familiares": familiares,
		"total":      len(familiares),
	})
}

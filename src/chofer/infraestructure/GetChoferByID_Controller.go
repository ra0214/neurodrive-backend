package infraestructure

import (
	"log"
	"net/http"
	"strconv"

	"neurodrive/src/chofer/application"

	"github.com/gin-gonic/gin"
)

// GetChoferByIDController maneja la búsqueda de un chofer por ID.
type GetChoferByIDController struct {
	useCase *application.GetChoferByID
}

func NewGetChoferByIDController(useCase *application.GetChoferByID) *GetChoferByIDController {
	return &GetChoferByIDController{useCase: useCase}
}

// Execute maneja GET /choferes/:id
// - Retorna 200 OK con los datos del chofer
// - Retorna 400 si el ID no es un número válido
// - Retorna 404 si el chofer no existe
func (ctrl *GetChoferByIDController) Execute(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID de chofer inválido"})
		return
	}

	chofer, err := ctrl.useCase.Execute(int32(id))
	if err != nil {
		log.Printf("[GetChoferByID] Error: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"chofer": chofer})
}

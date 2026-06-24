package infraestructure

import (
	"log"
	"net/http"

	"neurodrive/src/chofer/application"

	"github.com/gin-gonic/gin"
)

// ViewChofereController maneja GET de todos los choferes.
type ViewChoferesController struct {
	useCase *application.ViewChoferes
}

func NewViewChoferesController(useCase *application.ViewChoferes) *ViewChoferesController {
	return &ViewChoferesController{useCase: useCase}
}

// Execute maneja GET /choferes
// - Retorna 200 OK con la lista de choferes
// - Retorna 500 si hay error en la BD
func (ctrl *ViewChoferesController) Execute(c *gin.Context) {
	choferes, err := ctrl.useCase.Execute()
	if err != nil {
		log.Printf("[ViewChoferes] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "error al obtener choferes"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"choferes": choferes,
		"total":    len(choferes),
	})
}

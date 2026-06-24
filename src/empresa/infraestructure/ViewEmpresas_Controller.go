package infraestructure

import (
	"log"

	"neurodrive/src/empresa/application"

	"github.com/gin-gonic/gin"
)

// ── DTOs de salida ────────────────────────────────────────────────────────────

// viewEmpresasResponse es el payload de éxito para GET /api/v1/empresas (admin).
// Encapsula la lista y el conteo total para facilitar la paginación futura.
type viewEmpresasResponse struct {
	Empresas []empresaPublicPayload `json:"empresas"`
	Total    int                    `json:"total"`
}

// ── Controlador ───────────────────────────────────────────────────────────────

// ViewEmpresasController maneja GET /api/v1/empresas (ruta administrativa).
type ViewEmpresasController struct {
	useCase *application.ViewEmpresas
}

func NewViewEmpresasController(useCase *application.ViewEmpresas) *ViewEmpresasController {
	return &ViewEmpresasController{useCase: useCase}
}

// Handle maneja GET /api/v1/empresas
//
// Retorna todas las empresas registradas (sin exponer passwords).
// Protegida con JWT; útil para paneles administrativos.
//
// Códigos de estado:
//   - 200 OK      → lista de empresas retornada (puede ser vacía)
//   - 500 Internal → error al consultar la BD
func (ctrl *ViewEmpresasController) Handle(c *gin.Context) {
	empresas, err := ctrl.useCase.Execute()
	if err != nil {
		log.Printf("[ViewEmpresas] Error al obtener empresas: %v", err)
		RespondError(c, 500, "error al obtener la lista de empresas", err.Error())
		return
	}

	// Mapear a payload público (sin exponer campos sensibles)
	payload := make([]empresaPublicPayload, 0, len(empresas))
	for _, e := range empresas {
		payload = append(payload, empresaPublicPayload{
			ID:            e.ID,
			NombreEmpresa: e.NombreEmpresa,
			RFC:           e.RFC,
			Correo:        e.Correo,
		})
	}

	RespondSuccess(c, "empresas obtenidas correctamente", viewEmpresasResponse{
		Empresas: payload,
		Total:    len(payload),
	})
}

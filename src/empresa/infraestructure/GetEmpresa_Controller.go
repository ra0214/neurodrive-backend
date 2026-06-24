package infraestructure

import (
	"log"
	"net/http"

	"neurodrive/src/config/middleware"
	"neurodrive/src/empresa/application"

	"github.com/gin-gonic/gin"
)

// ── DTOs de salida ────────────────────────────────────────────────────────────

// getEmpresaResponse define los campos seguros de la empresa autenticada.
// PasswordHash nunca se incluye gracias al tag json:"-" en el dominio.
type getEmpresaResponse struct {
	ID            int32  `json:"id"`
	NombreEmpresa string `json:"nombre_empresa"`
	RFC           string `json:"rfc"`
	Telefono      string `json:"telefono"`
	Correo        string `json:"correo"`
}

// ── Controlador ───────────────────────────────────────────────────────────────

// GetEmpresaController maneja GET /api/v1/empresa (ruta protegida con JWT).
// Retorna los datos de la empresa autenticada extraída del token JWT.
type GetEmpresaController struct {
	useCase *application.GetEmpresa
}

func NewGetEmpresaController(useCase *application.GetEmpresa) *GetEmpresaController {
	return &GetEmpresaController{useCase: useCase}
}

// Handle maneja GET /api/v1/empresa
//
// Requiere: Header "Authorization: Bearer <token>" (validado por AuthMiddleware).
//
// Flujo:
//  1. Extrae el empresaID del contexto de Gin (inyectado por AuthMiddleware).
//  2. Verifica que el ID sea válido (el middleware debió rechazarlo antes).
//  3. Delega la consulta al caso de uso GetEmpresa.
//  4. Responde con 200 OK + datos públicos de la empresa.
//
// Códigos de estado:
//   - 200 OK          → empresa encontrada y datos retornados
//   - 401 Unauthorized → empresaID ausente en contexto (middleware no aplicado)
//   - 404 Not Found    → empresa no existe en la BD (raro si el token es válido)
//   - 500 Internal     → error inesperado al consultar la BD
func (ctrl *GetEmpresaController) Handle(c *gin.Context) {
	// 1. Extraer empresaID del contexto (puesto por AuthMiddleware)
	empresaID := middleware.GetEmpresaIDFromContext(c)
	if empresaID == 0 {
		c.JSON(http.StatusUnauthorized, APIErrorResponse{
			Error: "empresa no autenticada",
			Code:  "MISSING_EMPRESA_ID",
		})
		return
	}

	// 2. Ejecutar caso de uso
	empresa, err := ctrl.useCase.Execute(empresaID)
	if err != nil {
		log.Printf("[GetEmpresa] Error al obtener empresa ID=%d: %v", empresaID, err)
		RespondError(c, http.StatusNotFound, "empresa no encontrada", err.Error())
		return
	}

	log.Printf("[GetEmpresa] Datos de empresa ID=%d entregados correctamente", empresaID)

	// 3. Respuesta 200 OK con datos públicos
	RespondSuccess(c, "datos de empresa obtenidos", getEmpresaResponse{
		ID:            empresa.ID,
		NombreEmpresa: empresa.NombreEmpresa,
		RFC:           empresa.RFC,
		Telefono:      empresa.Telefono,
		Correo:        empresa.Correo,
	})
}

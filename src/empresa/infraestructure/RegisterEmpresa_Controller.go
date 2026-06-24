package infraestructure

import (
	"log"
	"net/http"
	"strings"

	"neurodrive/src/empresa/application"

	"github.com/gin-gonic/gin"
)

// ── DTOs de entrada ───────────────────────────────────────────────────────────

// registerEmpresaRequest define el JSON esperado para POST /api/v1/auth/register.
// Todos los tags json están mapeados explícitamente sin depender de ORMs.
type registerEmpresaRequest struct {
	NombreEmpresa string `json:"nombre_empresa"`
	RFC           string `json:"rfc"`
	Telefono      string `json:"telefono"`    // Opcional
	Correo        string `json:"correo"`
	Password      string `json:"password"`
}

// ── DTOs de salida ────────────────────────────────────────────────────────────

// registerEmpresaResponse es el payload de éxito para el registro.
type registerEmpresaResponse struct {
	EmpresaID int32 `json:"empresa_id"`
}

// ── Controlador ───────────────────────────────────────────────────────────────

// RegisterEmpresaController maneja POST /api/v1/auth/register.
type RegisterEmpresaController struct {
	useCase *application.RegisterEmpresa
}

func NewRegisterEmpresaController(useCase *application.RegisterEmpresa) *RegisterEmpresaController {
	return &RegisterEmpresaController{useCase: useCase}
}

// Handle maneja POST /api/v1/auth/register
//
// Flujo:
//  1. Parsea y valida el body JSON con DecodeJSONBody (seguro, 1 MB límite).
//  2. Valida que los campos obligatorios (nombre_empresa, rfc, correo, password) no estén vacíos.
//  3. Delega al caso de uso el hasheo bcrypt y la persistencia.
//  4. Responde con 201 Created + el ID generado por PostgreSQL (RETURNING id).
//
// Códigos de estado:
//   - 201 Created       → empresa registrada exitosamente
//   - 400 Bad Request   → JSON inválido, campos faltantes o validaciones fallidas
//   - 500 Internal      → error de persistencia en la BD
func (ctrl *RegisterEmpresaController) Handle(c *gin.Context) {
	// 1. Parseo seguro del body JSON
	var body registerEmpresaRequest
	if ok, _ := DecodeJSONBody(c, &body); !ok {
		return // DecodeJSONBody ya envió la respuesta 400
	}

	// 2. Normalizar y validar campos obligatorios
	body.NombreEmpresa = strings.TrimSpace(body.NombreEmpresa)
	body.RFC = strings.TrimSpace(body.RFC)
	body.Correo = strings.TrimSpace(body.Correo)
	body.Password = strings.TrimSpace(body.Password)

	missing := ValidateRequired(map[string]string{
		"nombre_empresa": body.NombreEmpresa,
		"rfc":            body.RFC,
		"correo":         body.Correo,
		"password":       body.Password,
	})
	if len(missing) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "campos obligatorios faltantes",
			"fields": missing,
		})
		return
	}

	// 3. Ejecutar caso de uso (hashea bcrypt y persiste)
	id, err := ctrl.useCase.Execute(
		body.NombreEmpresa,
		body.RFC,
		body.Telefono,
		body.Correo,
		body.Password,
	)
	if err != nil {
		log.Printf("[RegisterEmpresa] Error al registrar empresa '%s': %v", body.Correo, err)
		RespondError(c, http.StatusInternalServerError, "error al registrar la empresa", err.Error())
		return
	}

	log.Printf("[RegisterEmpresa] Empresa '%s' registrada con ID=%d", body.NombreEmpresa, id)

	// 4. Respuesta 201 Created con el ID generado
	RespondCreated(c, "empresa registrada correctamente", registerEmpresaResponse{
		EmpresaID: id,
	})
}

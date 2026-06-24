package infraestructure

import (
	"log"
	"net/http"
	"strings"

	"neurodrive/src/config/security"
	"neurodrive/src/empresa/application"

	"github.com/gin-gonic/gin"
)

// ── DTOs de entrada ───────────────────────────────────────────────────────────

// loginEmpresaRequest define el JSON de entrada para POST /api/v1/auth/login.
// Los tags json mapeados explícitamente evitan dependencias de ORMs.
type loginEmpresaRequest struct {
	Correo   string `json:"correo"`
	Password string `json:"password"`
}

// ── DTOs de salida ────────────────────────────────────────────────────────────

// loginEmpresaResponse es el payload de éxito para el login.
// Separa los datos seguros de la empresa del token JWT.
type loginEmpresaResponse struct {
	Token   string               `json:"token"`
	Empresa empresaPublicPayload `json:"empresa"`
}

// empresaPublicPayload agrupa los campos de empresa que pueden exponerse en la API.
// Nunca incluye PasswordHash (omitido en el dominio con json:"-").
type empresaPublicPayload struct {
	ID            int32  `json:"id"`
	NombreEmpresa string `json:"nombre_empresa"`
	RFC           string `json:"rfc"`
	Correo        string `json:"correo"`
}

// ── Controlador ───────────────────────────────────────────────────────────────

// LoginEmpresaController maneja POST /api/v1/auth/login.
type LoginEmpresaController struct {
	useCase    *application.LoginEmpresa
	jwtService security.JWTService
}

func NewLoginEmpresaController(useCase *application.LoginEmpresa) *LoginEmpresaController {
	return &LoginEmpresaController{
		useCase:    useCase,
		jwtService: security.NewJWTService(),
	}
}

// Handle maneja POST /api/v1/auth/login
//
// Flujo:
//  1. Parsea y valida el body JSON usando DecodeJSONBody (seguro, 1 MB límite).
//  2. Valida que correo y password no estén vacíos.
//  3. Delega la verificación de credenciales al caso de uso (bcrypt).
//  4. Genera el JWT si las credenciales son correctas.
//  5. Responde con 200 OK + token + datos públicos de la empresa.
//
// Códigos de estado:
//   - 200 OK            → credenciales correctas, token emitido
//   - 400 Bad Request   → JSON inválido o campos obligatorios faltantes
//   - 401 Unauthorized  → credenciales incorrectas
//   - 500 Internal      → error al generar el token JWT
func (ctrl *LoginEmpresaController) Handle(c *gin.Context) {
	// 1. Parseo seguro del body
	var body loginEmpresaRequest
	if ok, _ := DecodeJSONBody(c, &body); !ok {
		return // DecodeJSONBody ya envió la respuesta 400
	}

	// 2. Validación de campos obligatorios
	body.Correo = strings.TrimSpace(body.Correo)
	body.Password = strings.TrimSpace(body.Password)

	missing := ValidateRequired(map[string]string{
		"correo":   body.Correo,
		"password": body.Password,
	})
	if len(missing) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "campos obligatorios faltantes",
			"fields": missing,
		})
		return
	}

	// 3. Verificar credenciales (bcrypt interno en el caso de uso)
	empresa, err := ctrl.useCase.Execute(body.Correo, body.Password)
	if err != nil {
		log.Printf("[LoginEmpresa] Autenticación fallida para '%s': %v", body.Correo, err)
		c.JSON(http.StatusUnauthorized, APIErrorResponse{
			Error: "credenciales inválidas",
			Code:  "INVALID_CREDENTIALS",
		})
		return
	}

	// 4. Generar JWT
	token, err := ctrl.jwtService.GenerateToken(empresa.ID, empresa.Correo, empresa.NombreEmpresa)
	if err != nil {
		log.Printf("[LoginEmpresa] Error al generar token para empresa ID=%d: %v", empresa.ID, err)
		RespondError(c, http.StatusInternalServerError, "error al generar token de sesión")
		return
	}

	log.Printf("[LoginEmpresa] Login exitoso: empresa '%s' (ID=%d)", empresa.Correo, empresa.ID)

	// 5. Respuesta exitosa: 200 OK
	RespondSuccess(c, "login exitoso", loginEmpresaResponse{
		Token: token,
		Empresa: empresaPublicPayload{
			ID:            empresa.ID,
			NombreEmpresa: empresa.NombreEmpresa,
			RFC:           empresa.RFC,
			Correo:        empresa.Correo,
		},
	})
}

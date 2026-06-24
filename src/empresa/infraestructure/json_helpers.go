package infraestructure

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ── Tipos de respuesta estandarizados ────────────────────────────────────────

// APIResponse es el sobre (envelope) estándar para respuestas de éxito.
// Garantiza que todas las respuestas tengan Content-Type: application/json.
type APIResponse struct {
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// APIErrorResponse es el sobre estándar para respuestas de error.
type APIErrorResponse struct {
	Error   string `json:"error"`
	Details string `json:"details,omitempty"`
	Code    string `json:"code,omitempty"`
}

// ── Helpers de respuesta JSON ─────────────────────────────────────────────────

// RespondJSON envía una respuesta JSON con el código HTTP y payload indicados.
// Siempre establece el header Content-Type: application/json.
func RespondJSON(c *gin.Context, statusCode int, payload interface{}) {
	c.JSON(statusCode, payload)
}

// RespondSuccess es un atajo para respuestas 200 OK con un envelope estándar.
func RespondSuccess(c *gin.Context, message string, data interface{}) {
	RespondJSON(c, http.StatusOK, APIResponse{
		Message: message,
		Data:    data,
	})
}

// RespondCreated es un atajo para respuestas 201 Created.
func RespondCreated(c *gin.Context, message string, data interface{}) {
	RespondJSON(c, http.StatusCreated, APIResponse{
		Message: message,
		Data:    data,
	})
}

// RespondError envía un error con su código HTTP y mensaje de forma estandarizada.
func RespondError(c *gin.Context, statusCode int, errMsg string, details ...string) {
	resp := APIErrorResponse{Error: errMsg}
	if len(details) > 0 && details[0] != "" {
		resp.Details = details[0]
	}
	c.JSON(statusCode, resp)
	c.Abort()
}

// ── Parser seguro de JSON ─────────────────────────────────────────────────────

// DecodeJSONBody parsea de forma segura el body JSON de una petición entrante.
//
// Reglas de seguridad aplicadas:
//   - Rechaza bodies vacíos con 400 Bad Request.
//   - Usa json.NewDecoder con DisallowUnknownFields para detectar campos extraños.
//   - Limita el tamaño del body a 1 MB para prevenir ataques de payload masivo.
//   - Retorna mensajes de error descriptivos según el tipo de fallo.
//
// Retorna (true, nil) si el parseo fue exitoso; (false, error) si falló
// y ya envió la respuesta HTTP de error al cliente.
func DecodeJSONBody(c *gin.Context, dst interface{}) (ok bool, err error) {
	// Limitar tamaño del body a 1 MB
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)

	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()

	if decErr := dec.Decode(dst); decErr != nil {
		var syntaxErr *json.SyntaxError
		var unmarshalTypeErr *json.UnmarshalTypeError
		var maxBytesErr *http.MaxBytesError

		switch {
		case errors.As(decErr, &syntaxErr):
			msg := "JSON malformado"
			RespondError(c, http.StatusBadRequest, msg, decErr.Error())
			return false, decErr

		case errors.Is(decErr, io.ErrUnexpectedEOF):
			RespondError(c, http.StatusBadRequest, "JSON incompleto o truncado")
			return false, decErr

		case errors.As(decErr, &unmarshalTypeErr):
			msg := "tipo de dato incorrecto en campo: " + unmarshalTypeErr.Field
			RespondError(c, http.StatusBadRequest, msg)
			return false, decErr

		case strings.HasPrefix(decErr.Error(), "json: unknown field"):
			field := strings.TrimPrefix(decErr.Error(), "json: unknown field ")
			RespondError(c, http.StatusBadRequest, "campo desconocido en la petición: "+field)
			return false, decErr

		case errors.Is(decErr, io.EOF):
			RespondError(c, http.StatusBadRequest, "el cuerpo de la petición no puede estar vacío")
			return false, decErr

		case errors.As(decErr, &maxBytesErr):
			RespondError(c, http.StatusBadRequest, "el cuerpo de la petición excede el límite de 1 MB")
			return false, decErr

		default:
			RespondError(c, http.StatusBadRequest, "error al procesar la petición", decErr.Error())
			return false, decErr
		}
	}

	// Verificar que no haya más de un objeto JSON en el body
	if dec.More() {
		RespondError(c, http.StatusBadRequest, "el cuerpo solo puede contener un objeto JSON")
		return false, errors.New("multiple JSON objects in body")
	}

	return true, nil
}

// ValidateRequired verifica que los campos obligatorios no estén vacíos.
// Retorna un mapa con los campos faltantes; el mapa estará vacío si todo es correcto.
func ValidateRequired(fields map[string]string) map[string]string {
	missing := make(map[string]string)
	for fieldName, value := range fields {
		if strings.TrimSpace(value) == "" {
			missing[fieldName] = "este campo es obligatorio"
		}
	}
	return missing
}

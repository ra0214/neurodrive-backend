package infraestructure

import (
	"neurodrive/src/config/middleware"
	"neurodrive/src/empresa/application"
	"neurodrive/src/empresa/domain"

	"github.com/gin-gonic/gin"
)

// SetupRouter inyecta dependencias y registra todas las rutas del módulo Empresa
// bajo el prefijo versionado /api/v1/.
//
// Estructura de rutas:
//
//	POST   /api/v1/auth/register  → Registro de nuevas empresas (público)
//	POST   /api/v1/auth/login     → Autenticación y emisión de JWT (público)
//	GET    /api/v1/empresa        → Datos de la empresa autenticada (protegida con JWT)
//	GET    /api/v1/empresas       → Lista de todas las empresas (protegida con JWT, admin)
func SetupRouter(repo domain.IEmpresa, r *gin.Engine) {
	// ── Inicialización de casos de uso (Capa Application) ────────────────────
	registerUseCase := application.NewRegisterEmpresa(repo)
	loginUseCase := application.NewLoginEmpresa(repo)
	getEmpresaUseCase := application.NewGetEmpresa(repo)
	viewEmpresasUseCase := application.NewViewEmpresas(repo)

	// ── Inicialización de controladores (Capa Infrastructure) ────────────────
	registerCtrl := NewRegisterEmpresaController(registerUseCase)
	loginCtrl := NewLoginEmpresaController(loginUseCase)
	getEmpresaCtrl := NewGetEmpresaController(getEmpresaUseCase)
	viewEmpresasCtrl := NewViewEmpresasController(viewEmpresasUseCase)

	// ── Grupos de rutas versionados ──────────────────────────────────────────
	v1 := r.Group("/api/v1")

	// Rutas públicas: autenticación (sin JWT)
	auth := v1.Group("/auth")
	auth.Use(middleware.AuthRateLimiter.LimitMiddleware()) // Límite estricto de seguridad para auth
	{
		// POST /api/v1/auth/register → 201 Created | 400 Bad Request | 500 Internal
		auth.POST("/register", registerCtrl.Handle)

		// POST /api/v1/auth/login → 200 OK | 400 Bad Request | 401 Unauthorized | 500 Internal
		auth.POST("/login", loginCtrl.Handle)
	}

	// Rutas protegidas: requieren Header "Authorization: Bearer <token>"
	protected := v1.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		// GET /api/v1/empresa → 200 OK | 401 Unauthorized | 404 Not Found | 500 Internal
		protected.GET("/empresa", getEmpresaCtrl.Handle)

		// GET /api/v1/empresas → 200 OK | 401 Unauthorized | 500 Internal (admin)
		protected.GET("/empresas", viewEmpresasCtrl.Handle)
	}
}

// Init es el punto de entrada del módulo Empresa, llamado desde main.go.
// Instancia el repositorio PostgreSQL y registra las rutas en el engine de Gin.
func Init(r *gin.Engine) {
	repo := NewPostgreSQL()
	SetupRouter(repo, r)
}

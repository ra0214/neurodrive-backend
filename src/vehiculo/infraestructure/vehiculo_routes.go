package infraestructure

import (
	"log"
	"net/http"
	"strconv"

	"neurodrive/src/config/middleware"
	"neurodrive/src/vehiculo/application"
	"neurodrive/src/vehiculo/domain"

	"github.com/gin-gonic/gin"
)

// --- CreateVehiculo ---

type CreateVehiculoController struct{ useCase *application.CreateVehiculo }

func NewCreateVehiculoController(uc *application.CreateVehiculo) *CreateVehiculoController {
	return &CreateVehiculoController{useCase: uc}
}

type CreateVehiculoRequestBody struct {
	Placas          string `json:"placas"            binding:"required"`
	NumeroEconomico string `json:"numero_economico"  binding:"required"`
	Modelo          string `json:"modelo"            binding:"required"`
	Marca           string `json:"marca"             binding:"required"`
}

func (ctrl *CreateVehiculoController) Execute(c *gin.Context) {
	empresaID := middleware.GetEmpresaIDFromContext(c)
	if empresaID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "empresa no autenticada"})
		return
	}
	var body CreateVehiculoRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := ctrl.useCase.Execute(empresaID, body.Placas, body.NumeroEconomico, body.Modelo, body.Marca)
	if err != nil {
		log.Printf("[CreateVehiculo] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "vehículo registrado correctamente", "vehiculo_id": id})
}

// --- ViewVehiculos ---

type ViewVehiculosController struct{ useCase *application.ViewVehiculos }

func NewViewVehiculosController(uc *application.ViewVehiculos) *ViewVehiculosController {
	return &ViewVehiculosController{useCase: uc}
}

func (ctrl *ViewVehiculosController) Execute(c *gin.Context) {
	empresaID := middleware.GetEmpresaIDFromContext(c)
	if empresaID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "empresa no autenticada"})
		return
	}
	vehiculos, err := ctrl.useCase.Execute(empresaID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"vehiculos": vehiculos, "total": len(vehiculos)})
}

// --- DeleteVehiculo ---

type DeleteVehiculoController struct{ useCase *application.DeleteVehiculo }

func NewDeleteVehiculoController(uc *application.DeleteVehiculo) *DeleteVehiculoController {
	return &DeleteVehiculoController{useCase: uc}
}

func (ctrl *DeleteVehiculoController) Execute(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}
	if err := ctrl.useCase.Execute(int32(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "vehículo eliminado correctamente"})
}

// --- Routes ---

func SetupRouter(repo domain.IVehiculo, r *gin.Engine) {
	createUC := application.NewCreateVehiculo(repo)
	viewUC := application.NewViewVehiculos(repo)
	deleteUC := application.NewDeleteVehiculo(repo)

	createCtrl := NewCreateVehiculoController(createUC)
	viewCtrl := NewViewVehiculosController(viewUC)
	deleteCtrl := NewDeleteVehiculoController(deleteUC)

	r.POST("/vehiculos", middleware.AuthMiddleware(), createCtrl.Execute)
	r.GET("/vehiculos", middleware.AuthMiddleware(), viewCtrl.Execute)
	r.DELETE("/vehiculos/:id", middleware.AuthMiddleware(), deleteCtrl.Execute)
}

func Init(r *gin.Engine) {
	SetupRouter(NewPostgreSQL(), r)
}

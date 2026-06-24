package infraestructure

import (
	"log"
	"net/http"
	"strconv"

	"neurodrive/src/config/middleware"
	"neurodrive/src/dispositivo/application"
	"neurodrive/src/dispositivo/domain"

	"github.com/gin-gonic/gin"
)

// --- CreateDispositivo ---

type CreateDispositivoController struct{ useCase *application.CreateDispositivo }

func NewCreateDispositivoController(uc *application.CreateDispositivo) *CreateDispositivoController {
	return &CreateDispositivoController{useCase: uc}
}

type CreateDispositivoRequestBody struct {
	IDVehiculo     int32  `json:"id_vehiculo"      binding:"required"`
	NumeroSerieMac string `json:"numero_serie_mac" binding:"required"`
	TokenAuthMqtt  string `json:"token_auth_mqtt"  binding:"required"`
	Estatus        string `json:"estatus"`
}

func (ctrl *CreateDispositivoController) Execute(c *gin.Context) {
	var body CreateDispositivoRequestBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := ctrl.useCase.Execute(body.IDVehiculo, body.NumeroSerieMac, body.TokenAuthMqtt, body.Estatus)
	if err != nil {
		log.Printf("[CreateDispositivo] Error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "dispositivo registrado correctamente", "dispositivo_id": id})
}

// --- ViewDispositivosByVehiculo ---

type ViewDispositivosController struct{ useCase *application.ViewDispositivosByVehiculo }

func NewViewDispositivosController(uc *application.ViewDispositivosByVehiculo) *ViewDispositivosController {
	return &ViewDispositivosController{useCase: uc}
}

func (ctrl *ViewDispositivosController) Execute(c *gin.Context) {
	idVehiculo, err := strconv.ParseInt(c.Param("idVehiculo"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "idVehiculo inválido"})
		return
	}
	dispositivos, err := ctrl.useCase.Execute(int32(idVehiculo))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"dispositivos": dispositivos, "total": len(dispositivos)})
}

// --- Routes ---

func SetupRouter(repo domain.IDispositivo, r *gin.Engine) {
	createUC := application.NewCreateDispositivo(repo)
	viewUC := application.NewViewDispositivosByVehiculo(repo)

	createCtrl := NewCreateDispositivoController(createUC)
	viewCtrl := NewViewDispositivosController(viewUC)

	r.POST("/dispositivos", middleware.AuthMiddleware(), createCtrl.Execute)
	r.GET("/dispositivos/vehiculo/:idVehiculo", middleware.AuthMiddleware(), viewCtrl.Execute)
}

func Init(r *gin.Engine) {
	SetupRouter(NewPostgreSQL(), r)
}

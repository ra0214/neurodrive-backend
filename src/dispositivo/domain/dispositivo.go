package domain

// IDispositivo define el contrato del repositorio para el hardware IoT ESP32.
type IDispositivo interface {
	CreateDispositivo(idVehiculo int32, numeroSerieMac, tokenAuthMqtt, estatus string) (int32, error)
	GetDispositivoByID(id int32) (*Dispositivo, error)
	GetDispositivosByVehiculo(idVehiculo int32) ([]Dispositivo, error)
	GetDispositivoByMac(mac string) (*Dispositivo, error)
	UpdateEstatus(id int32, estatus string) error
	DeleteDispositivo(id int32) error
}

// Dispositivo representa la tarjeta ESP32 instalada en un vehículo.
// El token_auth_mqtt es la credencial de autenticación del broker MQTT.
type Dispositivo struct {
	ID             int32  `json:"id"`
	IDVehiculo     int32  `json:"id_vehiculo"`
	NumeroSerieMac string `json:"numero_serie_mac"`
	TokenAuthMqtt  string `json:"token_auth_mqtt,omitempty"` // omitempty en respuestas públicas
	Estatus        string `json:"estatus"` // "activo" | "inactivo" | "en_mantenimiento"
}

func NewDispositivo(idVehiculo int32, numeroSerieMac, tokenAuthMqtt, estatus string) *Dispositivo {
	return &Dispositivo{
		IDVehiculo:     idVehiculo,
		NumeroSerieMac: numeroSerieMac,
		TokenAuthMqtt:  tokenAuthMqtt,
		Estatus:        estatus,
	}
}

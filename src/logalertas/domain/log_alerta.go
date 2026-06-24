package domain

import "time"

// NivelFatiga define los posibles niveles de alerta de fatiga del chofer.
// Verde = normal, Amarillo = precaución, Rojo = peligro inmediato.
type NivelFatiga string

const (
	NivelVerde    NivelFatiga = "Verde"
	NivelAmarillo NivelFatiga = "Amarillo"
	NivelRojo     NivelFatiga = "Rojo"
)

// ILogAlertas define el contrato del repositorio para la telemetría MQTT.
// Esta tabla recibe datos en tiempo real desde los dispositivos ESP32 y
// alimentará el módulo de minería de datos K-Means.
type ILogAlertas interface {
	CreateLog(idDispositivo, idChofer int32, fechaHora time.Time, nivelFatiga NivelFatiga, duracionParpadeoMs int32) (int32, error)
	GetLogByID(id int32) (*LogAlerta, error)
	GetLogsByChofer(idChofer int32) ([]LogAlerta, error)
	GetLogsByDispositivo(idDispositivo int32) ([]LogAlerta, error)
	GetLogsByNivel(nivelFatiga NivelFatiga) ([]LogAlerta, error)
	GetAllLogs() ([]LogAlerta, error)
	DeleteLog(id int32) error
}

// LogAlerta representa un evento de telemetría capturado por el ESP32.
// DuracionParpadeoMs es la duración del parpadeo en milisegundos, dato clave
// para el análisis K-Means de clasificación de fatiga.
type LogAlerta struct {
	ID                 int32       `json:"id"`
	IDDispositivo      int32       `json:"id_dispositivo"`
	IDChofer           int32       `json:"id_chofer"`
	FechaHora          time.Time   `json:"fecha_hora"`
	NivelFatiga        NivelFatiga `json:"nivel_fatiga"`
	DuracionParpadeoMs int32       `json:"duracion_parpadeo_ms"`
}

// NewLogAlerta es el constructor de la entidad de dominio.
func NewLogAlerta(idDispositivo, idChofer int32, fechaHora time.Time, nivelFatiga NivelFatiga, duracionMs int32) *LogAlerta {
	return &LogAlerta{
		IDDispositivo:      idDispositivo,
		IDChofer:           idChofer,
		FechaHora:          fechaHora,
		NivelFatiga:        nivelFatiga,
		DuracionParpadeoMs: duracionMs,
	}
}

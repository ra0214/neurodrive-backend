package application

import (
	"errors"
	"fmt"
	"time"

	"neurodrive/src/logalertas/domain"
)

// CreateLog encapsula el caso de uso de ingesta de telemetría MQTT.
// Este use case es el punto de entrada de los datos enviados por los dispositivos ESP32.
// Los datos almacenados aquí alimentarán el módulo de minería de datos K-Means.
type CreateLog struct {
	db domain.ILogAlertas
}

func NewCreateLog(db domain.ILogAlertas) *CreateLog {
	return &CreateLog{db: db}
}

// Execute valida y persiste un nuevo evento de telemetría.
// El nivel de fatiga debe ser uno de: Verde, Amarillo, Rojo.
func (uc *CreateLog) Execute(idDispositivo, idChofer int32, fechaHora time.Time, nivelFatiga domain.NivelFatiga, duracionParpadeoMs int32) (int32, error) {
	if idDispositivo <= 0 {
		return 0, errors.New("id_dispositivo es obligatorio y debe ser mayor a 0")
	}
	if idChofer <= 0 {
		return 0, errors.New("id_chofer es obligatorio y debe ser mayor a 0")
	}
	if fechaHora.IsZero() {
		fechaHora = time.Now() // Si no se provee, usar timestamp actual del servidor
	}
	if nivelFatiga != domain.NivelVerde && nivelFatiga != domain.NivelAmarillo && nivelFatiga != domain.NivelRojo {
		return 0, errors.New("nivel_fatiga inválido: debe ser Verde, Amarillo o Rojo")
	}
	if duracionParpadeoMs < 0 {
		return 0, errors.New("duracion_parpadeo_ms no puede ser negativo")
	}

	id, err := uc.db.CreateLog(idDispositivo, idChofer, fechaHora, nivelFatiga, duracionParpadeoMs)
	if err != nil {
		return 0, fmt.Errorf("error al registrar log de alerta: %w", err)
	}
	return id, nil
}

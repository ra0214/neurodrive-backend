package application

import (
	"fmt"
	"neurodrive/src/dispositivo/domain"
)

type ViewDispositivosByVehiculo struct{ db domain.IDispositivo }

func NewViewDispositivosByVehiculo(db domain.IDispositivo) *ViewDispositivosByVehiculo {
	return &ViewDispositivosByVehiculo{db: db}
}

func (uc *ViewDispositivosByVehiculo) Execute(idVehiculo int32) ([]domain.Dispositivo, error) {
	result, err := uc.db.GetDispositivosByVehiculo(idVehiculo)
	if err != nil {
		return nil, fmt.Errorf("error al obtener dispositivos: %w", err)
	}
	return result, nil
}

package application

import (
	"errors"
	"fmt"
	"neurodrive/src/dispositivo/domain"
)

type CreateDispositivo struct{ db domain.IDispositivo }

func NewCreateDispositivo(db domain.IDispositivo) *CreateDispositivo {
	return &CreateDispositivo{db: db}
}

func (uc *CreateDispositivo) Execute(idVehiculo int32, mac, tokenMqtt, estatus string) (int32, error) {
	if mac == "" {
		return 0, errors.New("numero_serie_mac es obligatorio")
	}
	if tokenMqtt == "" {
		return 0, errors.New("token_auth_mqtt es obligatorio")
	}
	if estatus == "" {
		estatus = "activo"
	}
	id, err := uc.db.CreateDispositivo(idVehiculo, mac, tokenMqtt, estatus)
	if err != nil {
		return 0, fmt.Errorf("error al registrar dispositivo: %w", err)
	}
	return id, nil
}

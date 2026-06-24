package application

import (
	"errors"
	"fmt"
	"neurodrive/src/vehiculo/domain"
)

type CreateVehiculo struct{ db domain.IVehiculo }

func NewCreateVehiculo(db domain.IVehiculo) *CreateVehiculo { return &CreateVehiculo{db: db} }

func (uc *CreateVehiculo) Execute(idEmpresa int32, placas, numeroEconomico, modelo, marca string) (int32, error) {
	if idEmpresa <= 0 {
		return 0, errors.New("id_empresa inválido")
	}
	if placas == "" {
		return 0, errors.New("las placas son obligatorias")
	}
	id, err := uc.db.CreateVehiculo(idEmpresa, placas, numeroEconomico, modelo, marca)
	if err != nil {
		return 0, fmt.Errorf("error al registrar vehículo: %w", err)
	}
	return id, nil
}

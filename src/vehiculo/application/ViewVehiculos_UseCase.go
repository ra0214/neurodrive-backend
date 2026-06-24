package application

import (
	"fmt"
	"neurodrive/src/vehiculo/domain"
)

type ViewVehiculos struct{ db domain.IVehiculo }

func NewViewVehiculos(db domain.IVehiculo) *ViewVehiculos { return &ViewVehiculos{db: db} }

func (uc *ViewVehiculos) Execute(idEmpresa int32) ([]domain.Vehiculo, error) {
	vehiculos, err := uc.db.GetVehiculosByEmpresa(idEmpresa)
	if err != nil {
		return nil, fmt.Errorf("error al obtener vehículos: %w", err)
	}
	return vehiculos, nil
}

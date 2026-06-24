package application

import (
	"fmt"
	"neurodrive/src/vehiculo/domain"
)

type DeleteVehiculo struct{ db domain.IVehiculo }

func NewDeleteVehiculo(db domain.IVehiculo) *DeleteVehiculo { return &DeleteVehiculo{db: db} }

func (uc *DeleteVehiculo) Execute(id int32) error {
	if err := uc.db.DeleteVehiculo(id); err != nil {
		return fmt.Errorf("error al eliminar vehículo ID=%d: %w", id, err)
	}
	return nil
}

package application

import (
	"errors"
	"fmt"
	"time"

	"neurodrive/src/asignacionturno/domain"
)

// UpdateAsignacion encapsula el caso de uso de edición de un turno laboral.
type UpdateAsignacion struct {
	db domain.IAsignacionTurno
}

func NewUpdateAsignacion(db domain.IAsignacionTurno) *UpdateAsignacion {
	return &UpdateAsignacion{db: db}
}

// Execute actualiza los datos de una asignación existente.
func (uc *UpdateAsignacion) Execute(id, idChofer, idVehiculo int32, fechaAsignacion time.Time, horaEntrada, horaSalida string) error {
	if id <= 0 {
		return errors.New("el ID de la asignación debe ser mayor a 0")
	}
	if idChofer <= 0 || idVehiculo <= 0 {
		return errors.New("id_chofer e id_vehiculo son obligatorios")
	}

	if err := uc.db.UpdateAsignacion(id, idChofer, idVehiculo, fechaAsignacion, horaEntrada, horaSalida); err != nil {
		return fmt.Errorf("error al actualizar asignación ID=%d: %w", id, err)
	}
	return nil
}

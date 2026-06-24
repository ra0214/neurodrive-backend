package application

import (
	"errors"
	"fmt"
	"time"

	"neurodrive/src/asignacionturno/domain"
)

// CreateAsignacion encapsula el caso de uso de creación de un turno laboral.
// Valida que no haya conflictos lógicos antes de delegar la persistencia.
type CreateAsignacion struct {
	db domain.IAsignacionTurno
}

func NewCreateAsignacion(db domain.IAsignacionTurno) *CreateAsignacion {
	return &CreateAsignacion{db: db}
}

// Execute crea una nueva asignación de turno vinculando un chofer a un vehículo.
// Regla de negocio: no permite asignar turnos con chofer o vehículo en ID <= 0.
func (uc *CreateAsignacion) Execute(idChofer, idVehiculo int32, fechaAsignacion time.Time, horaEntrada, horaSalida string) (int32, error) {
	if idChofer <= 0 {
		return 0, errors.New("el id_chofer es obligatorio y debe ser mayor a 0")
	}
	if idVehiculo <= 0 {
		return 0, errors.New("el id_vehiculo es obligatorio y debe ser mayor a 0")
	}
	if horaEntrada == "" || horaSalida == "" {
		return 0, errors.New("hora_entrada y hora_salida son obligatorias")
	}
	if fechaAsignacion.IsZero() {
		return 0, errors.New("fecha_asignacion es obligatoria")
	}

	id, err := uc.db.CreateAsignacion(idChofer, idVehiculo, fechaAsignacion, horaEntrada, horaSalida)
	if err != nil {
		return 0, fmt.Errorf("error al crear asignación de turno: %w", err)
	}
	return id, nil
}

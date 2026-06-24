package application

import (
	"errors"
	"fmt"
	"neurodrive/src/asignacionturno/domain"
)

// DeleteAsignacion encapsula el caso de uso de eliminación de un turno laboral.
type DeleteAsignacion struct {
	db domain.IAsignacionTurno
}

func NewDeleteAsignacion(db domain.IAsignacionTurno) *DeleteAsignacion {
	return &DeleteAsignacion{db: db}
}

// Execute elimina una asignación de turno por su ID.
func (uc *DeleteAsignacion) Execute(id int32) error {
	if id <= 0 {
		return errors.New("el ID de la asignación debe ser mayor a 0")
	}
	if err := uc.db.DeleteAsignacion(id); err != nil {
		return fmt.Errorf("error al eliminar asignación ID=%d: %w", id, err)
	}
	return nil
}

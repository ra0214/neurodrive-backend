package application

import (
	"fmt"
	"neurodrive/src/asignacionturno/domain"
)

// GetAsignacionByID encapsula el caso de uso de consulta de un turno por su ID.
type GetAsignacionByID struct {
	db domain.IAsignacionTurno
}

func NewGetAsignacionByID(db domain.IAsignacionTurno) *GetAsignacionByID {
	return &GetAsignacionByID{db: db}
}

// Execute retorna una asignación de turno específica por su ID primario.
func (uc *GetAsignacionByID) Execute(id int32) (*domain.AsignacionTurno, error) {
	asignacion, err := uc.db.GetAsignacionByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener asignación ID=%d: %w", id, err)
	}
	return asignacion, nil
}

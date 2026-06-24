package application

import (
	"fmt"
	"neurodrive/src/asignacionturno/domain"
)

// ViewAsignaciones encapsula el caso de uso de consulta de todos los turnos.
type ViewAsignaciones struct {
	db domain.IAsignacionTurno
}

func NewViewAsignaciones(db domain.IAsignacionTurno) *ViewAsignaciones {
	return &ViewAsignaciones{db: db}
}

// Execute retorna la lista completa de asignaciones de turno registradas.
func (uc *ViewAsignaciones) Execute() ([]domain.AsignacionTurno, error) {
	asignaciones, err := uc.db.GetAllAsignaciones()
	if err != nil {
		return nil, fmt.Errorf("error al obtener asignaciones: %w", err)
	}
	return asignaciones, nil
}

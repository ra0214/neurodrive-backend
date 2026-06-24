package application

import (
	"fmt"
	"neurodrive/src/asignacionturno/domain"
)

// GetAsignacionesByChofer encapsula el caso de uso de historial de turnos de un chofer.
// Útil para auditoría y para el módulo de minería de datos (K-Means).
type GetAsignacionesByChofer struct {
	db domain.IAsignacionTurno
}

func NewGetAsignacionesByChofer(db domain.IAsignacionTurno) *GetAsignacionesByChofer {
	return &GetAsignacionesByChofer{db: db}
}

// Execute retorna todos los turnos asignados a un chofer específico.
func (uc *GetAsignacionesByChofer) Execute(idChofer int32) ([]domain.AsignacionTurno, error) {
	asignaciones, err := uc.db.GetAsignacionesByChofer(idChofer)
	if err != nil {
		return nil, fmt.Errorf("error al obtener turnos del chofer ID=%d: %w", idChofer, err)
	}
	return asignaciones, nil
}

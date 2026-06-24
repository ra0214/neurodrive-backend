package application

import (
	"fmt"

	"neurodrive/src/logalertas/domain"
)

// GetLogsByChofer encapsula el caso de uso de consulta de logs por chofer.
// Útil para el dashboard de la empresa y para el análisis K-Means individual.
type GetLogsByChofer struct {
	db domain.ILogAlertas
}

func NewGetLogsByChofer(db domain.ILogAlertas) *GetLogsByChofer {
	return &GetLogsByChofer{db: db}
}

// Execute retorna el historial de eventos de fatiga de un chofer específico.
func (uc *GetLogsByChofer) Execute(idChofer int32) ([]domain.LogAlerta, error) {
	if idChofer <= 0 {
		return nil, fmt.Errorf("id_chofer debe ser mayor a 0")
	}
	logs, err := uc.db.GetLogsByChofer(idChofer)
	if err != nil {
		return nil, fmt.Errorf("error al obtener logs del chofer %d: %w", idChofer, err)
	}
	return logs, nil
}

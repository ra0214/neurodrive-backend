package application

import (
	"fmt"

	"neurodrive/src/logalertas/domain"
)

// ViewLogs encapsula el caso de uso de listado de todos los logs de alerta.
type ViewLogs struct {
	db domain.ILogAlertas
}

func NewViewLogs(db domain.ILogAlertas) *ViewLogs {
	return &ViewLogs{db: db}
}

// Execute retorna todos los eventos de telemetría registrados.
func (uc *ViewLogs) Execute() ([]domain.LogAlerta, error) {
	logs, err := uc.db.GetAllLogs()
	if err != nil {
		return nil, fmt.Errorf("error al obtener logs de alerta: %w", err)
	}
	return logs, nil
}

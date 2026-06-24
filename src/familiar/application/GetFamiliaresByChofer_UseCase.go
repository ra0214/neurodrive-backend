package application

import (
	"fmt"

	"neurodrive/src/familiar/domain"
)

// GetFamiliaresByChofer encapsula el caso de uso de consulta de familiares por chofer.
// Usado por el sistema de alertas push para obtener los tokens FCM de destinatarios.
type GetFamiliaresByChofer struct {
	db domain.IFamiliar
}

func NewGetFamiliaresByChofer(db domain.IFamiliar) *GetFamiliaresByChofer {
	return &GetFamiliaresByChofer{db: db}
}

// Execute retorna todos los contactos de emergencia de un chofer específico.
func (uc *GetFamiliaresByChofer) Execute(idChofer int32) ([]domain.Familiar, error) {
	if idChofer <= 0 {
		return nil, fmt.Errorf("id_chofer debe ser mayor a 0")
	}
	familiares, err := uc.db.GetFamiliaresByChofer(idChofer)
	if err != nil {
		return nil, fmt.Errorf("error al obtener familiares del chofer %d: %w", idChofer, err)
	}
	return familiares, nil
}

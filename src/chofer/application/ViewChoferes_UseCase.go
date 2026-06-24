package application

import (
	"fmt"

	"neurodrive/src/chofer/domain"
)

// ViewChoferes encapsula el caso de uso de listado de todos los choferes.
type ViewChoferes struct {
	db domain.IChofer
}

func NewViewChoferes(db domain.IChofer) *ViewChoferes {
	return &ViewChoferes{db: db}
}

// Execute retorna todos los choferes registrados en el sistema.
func (uc *ViewChoferes) Execute() ([]domain.Chofer, error) {
	choferes, err := uc.db.GetAllChoferes()
	if err != nil {
		return nil, fmt.Errorf("error al obtener choferes: %w", err)
	}
	return choferes, nil
}

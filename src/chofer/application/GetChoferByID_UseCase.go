package application

import (
	"fmt"

	"neurodrive/src/chofer/domain"
)

// GetChoferByID encapsula el caso de uso de búsqueda de un chofer por su ID.
type GetChoferByID struct {
	db domain.IChofer
}

func NewGetChoferByID(db domain.IChofer) *GetChoferByID {
	return &GetChoferByID{db: db}
}

// Execute busca y retorna un chofer por su ID primario.
func (uc *GetChoferByID) Execute(id int32) (*domain.Chofer, error) {
	if id <= 0 {
		return nil, fmt.Errorf("id debe ser mayor a 0")
	}
	chofer, err := uc.db.GetChoferByID(id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener chofer: %w", err)
	}
	return chofer, nil
}

package application

import (
	"errors"
	"fmt"

	"neurodrive/src/familiar/domain"
)

// DeleteFamiliar encapsula el caso de uso de eliminación de un familiar.
type DeleteFamiliar struct {
	db domain.IFamiliar
}

func NewDeleteFamiliar(db domain.IFamiliar) *DeleteFamiliar {
	return &DeleteFamiliar{db: db}
}

// Execute elimina un familiar por su ID.
func (uc *DeleteFamiliar) Execute(id int32) error {
	if id <= 0 {
		return errors.New("id debe ser mayor a 0")
	}
	if err := uc.db.DeleteFamiliar(id); err != nil {
		return fmt.Errorf("error al eliminar familiar: %w", err)
	}
	return nil
}

package application

import (
	"errors"
	"fmt"

	"neurodrive/src/chofer/domain"
)

// DeleteChofer encapsula el caso de uso de eliminación de un chofer.
type DeleteChofer struct {
	db domain.IChofer
}

func NewDeleteChofer(db domain.IChofer) *DeleteChofer {
	return &DeleteChofer{db: db}
}

// Execute elimina un chofer por su ID.
func (uc *DeleteChofer) Execute(id int32) error {
	if id <= 0 {
		return errors.New("id debe ser mayor a 0")
	}
	if err := uc.db.DeleteChofer(id); err != nil {
		return fmt.Errorf("error al eliminar chofer: %w", err)
	}
	return nil
}

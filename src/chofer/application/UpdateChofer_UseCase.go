package application

import (
	"errors"
	"fmt"

	"neurodrive/src/chofer/domain"
)

// UpdateChofer encapsula el caso de uso de actualización de datos de un chofer.
type UpdateChofer struct {
	db domain.IChofer
}

func NewUpdateChofer(db domain.IChofer) *UpdateChofer {
	return &UpdateChofer{db: db}
}

// Execute actualiza los campos editables de un chofer existente.
func (uc *UpdateChofer) Execute(id int32, nombre, apellidos, numeroLicencia, telefono, estatus string) error {
	if id <= 0 {
		return errors.New("id debe ser mayor a 0")
	}
	if nombre == "" || apellidos == "" {
		return errors.New("nombre y apellidos son obligatorios")
	}
	if err := uc.db.UpdateChofer(id, nombre, apellidos, numeroLicencia, telefono, estatus); err != nil {
		return fmt.Errorf("error al actualizar chofer: %w", err)
	}
	return nil
}

package application

import (
	"errors"
	"fmt"

	"neurodrive/src/familiar/domain"
)

// CreateFamiliar encapsula el caso de uso de registro de un contacto de emergencia.
type CreateFamiliar struct {
	db domain.IFamiliar
}

func NewCreateFamiliar(db domain.IFamiliar) *CreateFamiliar {
	return &CreateFamiliar{db: db}
}

// Execute valida y registra un nuevo familiar/contacto de emergencia de un chofer.
func (uc *CreateFamiliar) Execute(idChofer int32, nombre, telefonoEmergencia, tokenFirebasePush string) (int32, error) {
	if idChofer <= 0 {
		return 0, errors.New("id_chofer es obligatorio y debe ser mayor a 0")
	}
	if nombre == "" {
		return 0, errors.New("nombre del familiar es obligatorio")
	}
	if telefonoEmergencia == "" {
		return 0, errors.New("telefono_emergencia es obligatorio")
	}

	id, err := uc.db.CreateFamiliar(idChofer, nombre, telefonoEmergencia, tokenFirebasePush)
	if err != nil {
		return 0, fmt.Errorf("error al registrar familiar: %w", err)
	}
	return id, nil
}

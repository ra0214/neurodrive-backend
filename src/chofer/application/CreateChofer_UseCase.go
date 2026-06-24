package application

import (
	"errors"
	"fmt"

	"neurodrive/src/chofer/domain"
)

// CreateChofer encapsula el caso de uso de registro de un nuevo chofer.
// Responsabilidades: validar campos obligatorios y delegar la persistencia al repositorio.
type CreateChofer struct {
	db domain.IChofer
}

func NewCreateChofer(db domain.IChofer) *CreateChofer {
	return &CreateChofer{db: db}
}

// Execute valida los datos de entrada y crea un nuevo chofer en la BD.
// El id_empresa se obtiene del JWT en el controlador y se pasa directamente aquí.
func (uc *CreateChofer) Execute(idEmpresa int32, nombre, apellidos, numeroLicencia, telefono, estatus string) (int32, error) {
	if idEmpresa <= 0 {
		return 0, errors.New("id_empresa es obligatorio y debe ser mayor a 0")
	}
	if nombre == "" || apellidos == "" {
		return 0, errors.New("nombre y apellidos son obligatorios")
	}
	if numeroLicencia == "" {
		return 0, errors.New("numero_licencia es obligatorio")
	}
	if estatus == "" {
		estatus = "activo"
	}

	id, err := uc.db.CreateChofer(idEmpresa, nombre, apellidos, numeroLicencia, telefono, estatus)
	if err != nil {
		return 0, fmt.Errorf("error al registrar chofer: %w", err)
	}
	return id, nil
}

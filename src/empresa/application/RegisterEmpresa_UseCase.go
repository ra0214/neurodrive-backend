package application

import (
	"errors"
	"fmt"
	"neurodrive/src/empresa/domain"

	"golang.org/x/crypto/bcrypt"
)

// RegisterEmpresa encapsula el caso de uso de registro de una nueva empresa.
// Responsabilidades: hashear la contraseña antes de persistirla.
type RegisterEmpresa struct {
	db domain.IEmpresa
}

func NewRegisterEmpresa(db domain.IEmpresa) *RegisterEmpresa {
	return &RegisterEmpresa{db: db}
}

// Execute valida los datos de entrada, hashea la contraseña con bcrypt
// y delega la persistencia al repositorio del dominio.
// Retorna el ID de la empresa creada o un error descriptivo.
func (uc *RegisterEmpresa) Execute(nombreEmpresa, rfc, telefono, correo, password string) (int32, error) {
	if correo == "" || password == "" || nombreEmpresa == "" {
		return 0, errors.New("nombre_empresa, correo y password son obligatorios")
	}
	if len(password) < 8 {
		return 0, errors.New("la contraseña debe tener al menos 8 caracteres")
	}

	// Hashear la contraseña con bcrypt (coste 12 = buen balance seguridad/rendimiento)
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return 0, fmt.Errorf("error al encriptar la contraseña: %w", err)
	}

	id, err := uc.db.SaveEmpresa(nombreEmpresa, rfc, telefono, correo, string(hashedBytes))
	if err != nil {
		return 0, fmt.Errorf("error al registrar empresa: %w", err)
	}
	return id, nil
}

package application

import (
	"errors"
	"neurodrive/src/empresa/domain"

	"golang.org/x/crypto/bcrypt"
)

// LoginEmpresa encapsula el caso de uso de autenticación de una empresa.
// Responsabilidades: verificar credenciales y retornar la entidad Empresa si son correctas.
// La generación del JWT ocurre en el controlador (capa de infraestructura).
type LoginEmpresa struct {
	db domain.IEmpresa
}

func NewLoginEmpresa(db domain.IEmpresa) *LoginEmpresa {
	return &LoginEmpresa{db: db}
}

// Execute busca la empresa por correo y verifica el hash bcrypt de la contraseña.
// Retorna la entidad Empresa (sin PasswordHash expuesto) o un error genérico de credenciales.
func (uc *LoginEmpresa) Execute(correo, password string) (*domain.Empresa, error) {
	empresa, err := uc.db.GetEmpresaByCorreo(correo)
	if err != nil {
		// Error genérico para no revelar si el correo existe o no (seguridad)
		return nil, errors.New("credenciales inválidas")
	}

	// Comparar la contraseña en texto plano con el hash almacenado
	if err := bcrypt.CompareHashAndPassword([]byte(empresa.PasswordHash), []byte(password)); err != nil {
		return nil, errors.New("credenciales inválidas")
	}

	return empresa, nil
}

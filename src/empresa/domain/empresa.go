package domain

// IEmpresa define el contrato del repositorio para la entidad Empresa.
// La capa de infraestructura (PostgreSQL) debe implementar esta interfaz.
type IEmpresa interface {
	SaveEmpresa(nombreEmpresa, rfc, telefono, correo, passwordHash string) (int32, error)
	GetEmpresaByCorreo(correo string) (*Empresa, error)
	GetEmpresaByID(id int32) (*Empresa, error)
	GetAllEmpresas() ([]Empresa, error)
}

// Empresa representa la entidad de negocio de una empresa dueña de flotilla.
// El campo PasswordHash se omite en las respuestas JSON con la directiva "-".
type Empresa struct {
	ID           int32  `json:"id"`
	NombreEmpresa string `json:"nombre_empresa"`
	RFC          string `json:"rfc"`
	Telefono     string `json:"telefono"`
	Correo       string `json:"correo"`
	PasswordHash string `json:"-"` // NUNCA se expone en respuestas JSON
}

// NewEmpresa es el constructor para crear una entidad Empresa pura de dominio.
func NewEmpresa(nombreEmpresa, rfc, telefono, correo, passwordHash string) *Empresa {
	return &Empresa{
		NombreEmpresa: nombreEmpresa,
		RFC:           rfc,
		Telefono:      telefono,
		Correo:        correo,
		PasswordHash:  passwordHash,
	}
}

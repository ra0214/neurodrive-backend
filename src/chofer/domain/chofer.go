package domain

// IChofer define el contrato del repositorio para la entidad Chofer.
// La capa de infraestructura (PostgreSQL) debe implementar esta interfaz.
type IChofer interface {
	CreateChofer(idEmpresa int32, nombre, apellidos, numeroLicencia, telefono, estatus string) (int32, error)
	GetChoferByID(id int32) (*Chofer, error)
	GetAllChoferes() ([]Chofer, error)
	GetChoferesByEmpresa(idEmpresa int32) ([]Chofer, error)
	UpdateChofer(id int32, nombre, apellidos, numeroLicencia, telefono, estatus string) error
	DeleteChofer(id int32) error
}

// Chofer representa al conductor de un vehículo de la flotilla.
// El estatus permite habilitar/deshabilitar choferes sin eliminarlos (baja lógica).
type Chofer struct {
	ID             int32  `json:"id"`
	IDEmpresa      int32  `json:"id_empresa"`
	Nombre         string `json:"nombre"`
	Apellidos      string `json:"apellidos"`
	NumeroLicencia string `json:"numero_licencia"`
	Telefono       string `json:"telefono"`
	Estatus        string `json:"estatus"` // "activo" | "inactivo" | "suspendido"
}

// NewChofer es el constructor para crear una entidad Chofer pura de dominio.
func NewChofer(idEmpresa int32, nombre, apellidos, numeroLicencia, telefono, estatus string) *Chofer {
	return &Chofer{
		IDEmpresa:      idEmpresa,
		Nombre:         nombre,
		Apellidos:      apellidos,
		NumeroLicencia: numeroLicencia,
		Telefono:       telefono,
		Estatus:        estatus,
	}
}

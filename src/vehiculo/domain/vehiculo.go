package domain

// IVehiculo define el contrato del repositorio para la entidad Vehiculo.
type IVehiculo interface {
	CreateVehiculo(idEmpresa int32, placas, numeroEconomico, modelo, marca string) (int32, error)
	GetVehiculoByID(id int32) (*Vehiculo, error)
	GetAllVehiculos() ([]Vehiculo, error)
	GetVehiculosByEmpresa(idEmpresa int32) ([]Vehiculo, error)
	UpdateVehiculo(id int32, placas, numeroEconomico, modelo, marca string) error
	DeleteVehiculo(id int32) error
}

// Vehiculo representa un vehículo de la flotilla de transporte de una empresa.
type Vehiculo struct {
	ID              int32  `json:"id"`
	IDEmpresa       int32  `json:"id_empresa"`
	Placas          string `json:"placas"`
	NumeroEconomico string `json:"numero_economico"`
	Modelo          string `json:"modelo"`
	Marca           string `json:"marca"`
}

func NewVehiculo(idEmpresa int32, placas, numeroEconomico, modelo, marca string) *Vehiculo {
	return &Vehiculo{
		IDEmpresa:       idEmpresa,
		Placas:          placas,
		NumeroEconomico: numeroEconomico,
		Modelo:          modelo,
		Marca:           marca,
	}
}

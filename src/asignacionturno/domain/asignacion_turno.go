package domain

import "time"

// IAsignacionTurno define el contrato del repositorio para la tabla asociativa AsignacionTurno.
// Esta entidad resuelve la relación M:N dinámica entre Choferes y Vehículos por turno laboral.
type IAsignacionTurno interface {
	CreateAsignacion(idChofer, idVehiculo int32, fechaAsignacion time.Time, horaEntrada, horaSalida string) (int32, error)
	GetAsignacionByID(id int32) (*AsignacionTurno, error)
	GetAllAsignaciones() ([]AsignacionTurno, error)
	GetAsignacionesByChofer(idChofer int32) ([]AsignacionTurno, error)
	GetAsignacionesByVehiculo(idVehiculo int32) ([]AsignacionTurno, error)
	GetAsignacionActivaByChofer(idChofer int32) (*AsignacionTurno, error)
	UpdateAsignacion(id int32, idChofer, idVehiculo int32, fechaAsignacion time.Time, horaEntrada, horaSalida string) error
	DeleteAsignacion(id int32) error
}

// AsignacionTurno representa un turno laboral asignado, vinculando un chofer a un vehículo
// en una fecha y rango horario específico. Resuelve la relación dinámica M:N.
type AsignacionTurno struct {
	ID             int32     `json:"id"`
	IDChofer       int32     `json:"id_chofer"`
	IDVehiculo     int32     `json:"id_vehiculo"`
	FechaAsignacion time.Time `json:"fecha_asignacion"`
	HoraEntrada    string    `json:"hora_entrada"`  // Formato "HH:MM"
	HoraSalida     string    `json:"hora_salida"`   // Formato "HH:MM"
}

// NewAsignacionTurno es el constructor de la entidad de dominio.
func NewAsignacionTurno(idChofer, idVehiculo int32, fechaAsignacion time.Time, horaEntrada, horaSalida string) *AsignacionTurno {
	return &AsignacionTurno{
		IDChofer:        idChofer,
		IDVehiculo:      idVehiculo,
		FechaAsignacion: fechaAsignacion,
		HoraEntrada:     horaEntrada,
		HoraSalida:      horaSalida,
	}
}

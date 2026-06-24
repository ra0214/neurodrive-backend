package infraestructure

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"neurodrive/src/asignacionturno/domain"
	"neurodrive/src/config"
)

// PostgreSQL es el adaptador de infraestructura que implementa domain.IAsignacionTurno.
type PostgreSQL struct {
	conn *config.Conn_PostgreSQL
}

// Verificación en tiempo de compilación.
var _ domain.IAsignacionTurno = (*PostgreSQL)(nil)

// NewPostgreSQL inicializa el adaptador con el pool de conexiones.
func NewPostgreSQL() domain.IAsignacionTurno {
	conn := config.GetDBPool()
	if conn.Err != "" {
		log.Fatalf("[AsignacionTurno/PostgreSQL] Error al conectar: %v", conn.Err)
	}
	return &PostgreSQL{conn: conn}
}

// CreateAsignacion inserta una nueva asignación de turno y retorna el ID generado.
func (pg *PostgreSQL) CreateAsignacion(idChofer, idVehiculo int32, fechaAsignacion time.Time, horaEntrada, horaSalida string) (int32, error) {
	query := `
		INSERT INTO asignaciones_turno (id_chofer, id_vehiculo, fecha_asignacion, hora_entrada, hora_salida)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	var id int32
	err := pg.conn.DB.QueryRow(query, idChofer, idVehiculo, fechaAsignacion, horaEntrada, horaSalida).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error al insertar asignación de turno: %v", err)
	}
	log.Printf("[AsignacionTurno/PostgreSQL] Asignación creada: ID=%d, Chofer=%d, Vehículo=%d", id, idChofer, idVehiculo)
	return id, nil
}

// GetAsignacionByID busca una asignación de turno por su ID primario.
func (pg *PostgreSQL) GetAsignacionByID(id int32) (*domain.AsignacionTurno, error) {
	query := `
		SELECT id, id_chofer, id_vehiculo, fecha_asignacion, hora_entrada, hora_salida
		FROM asignaciones_turno
		WHERE id = $1`

	row, err := pg.conn.FetchRow(query, id)
	if err != nil {
		return nil, fmt.Errorf("error al preparar consulta GetAsignacionByID: %v", err)
	}

	var a domain.AsignacionTurno
	if err := row.Scan(&a.ID, &a.IDChofer, &a.IDVehiculo, &a.FechaAsignacion, &a.HoraEntrada, &a.HoraSalida); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("asignación con ID=%d no encontrada", id)
		}
		return nil, fmt.Errorf("error al escanear asignación: %v", err)
	}
	return &a, nil
}

// GetAllAsignaciones retorna todas las asignaciones de turno registradas.
func (pg *PostgreSQL) GetAllAsignaciones() ([]domain.AsignacionTurno, error) {
	query := `
		SELECT id, id_chofer, id_vehiculo, fecha_asignacion, hora_entrada, hora_salida
		FROM asignaciones_turno
		ORDER BY fecha_asignacion DESC, hora_entrada DESC`

	rows, err := pg.conn.FetchRows(query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener asignaciones: %v", err)
	}
	defer rows.Close()

	return scanAsignaciones(rows)
}

// GetAsignacionesByChofer retorna el historial de turnos de un chofer específico.
func (pg *PostgreSQL) GetAsignacionesByChofer(idChofer int32) ([]domain.AsignacionTurno, error) {
	query := `
		SELECT id, id_chofer, id_vehiculo, fecha_asignacion, hora_entrada, hora_salida
		FROM asignaciones_turno
		WHERE id_chofer = $1
		ORDER BY fecha_asignacion DESC`

	rows, err := pg.conn.FetchRows(query, idChofer)
	if err != nil {
		return nil, fmt.Errorf("error al obtener turnos del chofer %d: %v", idChofer, err)
	}
	defer rows.Close()

	return scanAsignaciones(rows)
}

// GetAsignacionesByVehiculo retorna el historial de turnos de un vehículo específico.
func (pg *PostgreSQL) GetAsignacionesByVehiculo(idVehiculo int32) ([]domain.AsignacionTurno, error) {
	query := `
		SELECT id, id_chofer, id_vehiculo, fecha_asignacion, hora_entrada, hora_salida
		FROM asignaciones_turno
		WHERE id_vehiculo = $1
		ORDER BY fecha_asignacion DESC`

	rows, err := pg.conn.FetchRows(query, idVehiculo)
	if err != nil {
		return nil, fmt.Errorf("error al obtener turnos del vehículo %d: %v", idVehiculo, err)
	}
	defer rows.Close()

	return scanAsignaciones(rows)
}

// GetAsignacionActivaByChofer busca el turno activo actual de un chofer.
// "Activo" = la fecha de hoy y hora actual entre hora_entrada y hora_salida.
func (pg *PostgreSQL) GetAsignacionActivaByChofer(idChofer int32) (*domain.AsignacionTurno, error) {
	query := `
		SELECT id, id_chofer, id_vehiculo, fecha_asignacion, hora_entrada, hora_salida
		FROM asignaciones_turno
		WHERE id_chofer = $1
		  AND fecha_asignacion = CURRENT_DATE
		  AND hora_entrada <= TO_CHAR(NOW(), 'HH24:MI')
		  AND hora_salida  >= TO_CHAR(NOW(), 'HH24:MI')
		LIMIT 1`

	row, err := pg.conn.FetchRow(query, idChofer)
	if err != nil {
		return nil, fmt.Errorf("error al buscar turno activo del chofer %d: %v", idChofer, err)
	}

	var a domain.AsignacionTurno
	if err := row.Scan(&a.ID, &a.IDChofer, &a.IDVehiculo, &a.FechaAsignacion, &a.HoraEntrada, &a.HoraSalida); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("el chofer %d no tiene un turno activo en este momento", idChofer)
		}
		return nil, fmt.Errorf("error al escanear turno activo: %v", err)
	}
	return &a, nil
}

// UpdateAsignacion actualiza los datos de un turno laboral existente.
func (pg *PostgreSQL) UpdateAsignacion(id int32, idChofer, idVehiculo int32, fechaAsignacion time.Time, horaEntrada, horaSalida string) error {
	query := `
		UPDATE asignaciones_turno
		SET id_chofer = $1, id_vehiculo = $2, fecha_asignacion = $3, hora_entrada = $4, hora_salida = $5
		WHERE id = $6`

	result, err := pg.conn.ExecutePreparedQuery(query, idChofer, idVehiculo, fechaAsignacion, horaEntrada, horaSalida, id)
	if err != nil {
		return fmt.Errorf("error al actualizar asignación ID=%d: %v", id, err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("asignación con ID=%d no encontrada para actualizar", id)
	}
	return nil
}

// DeleteAsignacion elimina una asignación de turno por su ID.
func (pg *PostgreSQL) DeleteAsignacion(id int32) error {
	query := `DELETE FROM asignaciones_turno WHERE id = $1`
	result, err := pg.conn.ExecutePreparedQuery(query, id)
	if err != nil {
		return fmt.Errorf("error al eliminar asignación ID=%d: %v", id, err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("asignación con ID=%d no encontrada para eliminar", id)
	}
	log.Printf("[AsignacionTurno/PostgreSQL] Asignación ID=%d eliminada", id)
	return nil
}

// scanAsignaciones es un helper privado para escanear múltiples filas de asignación.
func scanAsignaciones(rows *sql.Rows) ([]domain.AsignacionTurno, error) {
	var lista []domain.AsignacionTurno
	for rows.Next() {
		var a domain.AsignacionTurno
		if err := rows.Scan(&a.ID, &a.IDChofer, &a.IDVehiculo, &a.FechaAsignacion, &a.HoraEntrada, &a.HoraSalida); err != nil {
			return nil, fmt.Errorf("error al escanear asignación: %v", err)
		}
		lista = append(lista, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar asignaciones: %v", err)
	}
	return lista, nil
}

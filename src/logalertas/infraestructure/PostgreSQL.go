package infraestructure

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"neurodrive/src/config"
	"neurodrive/src/logalertas/domain"
)

// PostgreSQL es el adaptador de infraestructura que implementa domain.ILogAlertas.
// Almacena la telemetría MQTT de los dispositivos ESP32 para análisis K-Means.
type PostgreSQL struct {
	conn *config.Conn_PostgreSQL
}

// Verificación en tiempo de compilación: PostgreSQL debe implementar ILogAlertas.
var _ domain.ILogAlertas = (*PostgreSQL)(nil)

// NewPostgreSQL inicializa el adaptador con el pool de conexiones compartido.
func NewPostgreSQL() domain.ILogAlertas {
	conn := config.GetDBPool()
	if conn.Err != "" {
		log.Fatalf("[LogAlertas/PostgreSQL] Error al conectar: %v", conn.Err)
	}
	return &PostgreSQL{conn: conn}
}

// CreateLog inserta un nuevo evento de telemetría y retorna el ID generado.
func (pg *PostgreSQL) CreateLog(idDispositivo, idChofer int32, fechaHora time.Time, nivelFatiga domain.NivelFatiga, duracionParpadeoMs int32) (int32, error) {
	query := `
		INSERT INTO log_alertas (id_dispositivo, id_chofer, fecha_hora, nivel_fatiga, duracion_parpadeo_ms)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	var id int32
	err := pg.conn.DB.QueryRow(query, idDispositivo, idChofer, fechaHora, string(nivelFatiga), duracionParpadeoMs).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error al insertar log de alerta: %v", err)
	}
	log.Printf("[LogAlertas/PostgreSQL] Log creado: ID=%d, Chofer=%d, Nivel=%s", id, idChofer, nivelFatiga)
	return id, nil
}

// GetLogByID busca un log de alerta por su ID primario.
func (pg *PostgreSQL) GetLogByID(id int32) (*domain.LogAlerta, error) {
	query := `
		SELECT id, id_dispositivo, id_chofer, fecha_hora, nivel_fatiga, duracion_parpadeo_ms
		FROM log_alertas
		WHERE id = $1`

	row, err := pg.conn.FetchRow(query, id)
	if err != nil {
		return nil, fmt.Errorf("error al preparar consulta GetLogByID: %v", err)
	}

	var l domain.LogAlerta
	var nivel string
	if err := row.Scan(&l.ID, &l.IDDispositivo, &l.IDChofer, &l.FechaHora, &nivel, &l.DuracionParpadeoMs); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("log con ID=%d no encontrado", id)
		}
		return nil, fmt.Errorf("error al escanear log: %v", err)
	}
	l.NivelFatiga = domain.NivelFatiga(nivel)
	return &l, nil
}

// GetLogsByChofer retorna todos los eventos de fatiga de un chofer específico.
func (pg *PostgreSQL) GetLogsByChofer(idChofer int32) ([]domain.LogAlerta, error) {
	query := `
		SELECT id, id_dispositivo, id_chofer, fecha_hora, nivel_fatiga, duracion_parpadeo_ms
		FROM log_alertas
		WHERE id_chofer = $1
		ORDER BY fecha_hora DESC`

	rows, err := pg.conn.FetchRows(query, idChofer)
	if err != nil {
		return nil, fmt.Errorf("error al obtener logs del chofer %d: %v", idChofer, err)
	}
	defer rows.Close()
	return scanLogs(rows)
}

// GetLogsByDispositivo retorna todos los eventos registrados por un dispositivo.
func (pg *PostgreSQL) GetLogsByDispositivo(idDispositivo int32) ([]domain.LogAlerta, error) {
	query := `
		SELECT id, id_dispositivo, id_chofer, fecha_hora, nivel_fatiga, duracion_parpadeo_ms
		FROM log_alertas
		WHERE id_dispositivo = $1
		ORDER BY fecha_hora DESC`

	rows, err := pg.conn.FetchRows(query, idDispositivo)
	if err != nil {
		return nil, fmt.Errorf("error al obtener logs del dispositivo %d: %v", idDispositivo, err)
	}
	defer rows.Close()
	return scanLogs(rows)
}

// GetLogsByNivel retorna todos los eventos filtrados por nivel de fatiga.
// Útil para generar reportes de incidentes críticos (Rojo) o de precaución (Amarillo).
func (pg *PostgreSQL) GetLogsByNivel(nivelFatiga domain.NivelFatiga) ([]domain.LogAlerta, error) {
	query := `
		SELECT id, id_dispositivo, id_chofer, fecha_hora, nivel_fatiga, duracion_parpadeo_ms
		FROM log_alertas
		WHERE nivel_fatiga = $1
		ORDER BY fecha_hora DESC`

	rows, err := pg.conn.FetchRows(query, string(nivelFatiga))
	if err != nil {
		return nil, fmt.Errorf("error al obtener logs por nivel %s: %v", nivelFatiga, err)
	}
	defer rows.Close()
	return scanLogs(rows)
}

// GetAllLogs retorna todos los logs de alerta ordenados por fecha descendente.
func (pg *PostgreSQL) GetAllLogs() ([]domain.LogAlerta, error) {
	query := `
		SELECT id, id_dispositivo, id_chofer, fecha_hora, nivel_fatiga, duracion_parpadeo_ms
		FROM log_alertas
		ORDER BY fecha_hora DESC`

	rows, err := pg.conn.FetchRows(query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener todos los logs: %v", err)
	}
	defer rows.Close()
	return scanLogs(rows)
}

// DeleteLog elimina un log de alerta por su ID.
func (pg *PostgreSQL) DeleteLog(id int32) error {
	result, err := pg.conn.ExecutePreparedQuery(`DELETE FROM log_alertas WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("error al eliminar log ID=%d: %v", id, err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("log con ID=%d no encontrado para eliminar", id)
	}
	log.Printf("[LogAlertas/PostgreSQL] Log ID=%d eliminado", id)
	return nil
}

// scanLogs es un helper privado para escanear múltiples filas de log.
func scanLogs(rows *sql.Rows) ([]domain.LogAlerta, error) {
	var lista []domain.LogAlerta
	for rows.Next() {
		var l domain.LogAlerta
		var nivel string
		if err := rows.Scan(&l.ID, &l.IDDispositivo, &l.IDChofer, &l.FechaHora, &nivel, &l.DuracionParpadeoMs); err != nil {
			return nil, fmt.Errorf("error al escanear log: %v", err)
		}
		l.NivelFatiga = domain.NivelFatiga(nivel)
		lista = append(lista, l)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar logs: %v", err)
	}
	return lista, nil
}

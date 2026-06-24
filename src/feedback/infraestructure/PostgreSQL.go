package infraestructure

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"neurodrive/src/config"
	"neurodrive/src/feedback/domain"
)

// PostgreSQL es el adaptador de infraestructura que implementa domain.IFeedback.
type PostgreSQL struct {
	conn *config.Conn_PostgreSQL
}

// Verificación en tiempo de compilación.
var _ domain.IFeedback = (*PostgreSQL)(nil)

// NewPostgreSQL inicializa el adaptador con el pool de conexiones compartido.
func NewPostgreSQL() domain.IFeedback {
	conn := config.GetDBPool()
	if conn.Err != "" {
		log.Fatalf("[Feedback/PostgreSQL] Error al conectar: %v", conn.Err)
	}
	return &PostgreSQL{conn: conn}
}

// CreateFeedback inserta una nueva reseña y retorna el ID generado.
func (pg *PostgreSQL) CreateFeedback(idChofer int32, calificacionEstrellas int32, comentario string, fecha time.Time) (int32, error) {
	query := `
		INSERT INTO feedback (id_chofer, calificacion_estrellas, comentario, fecha)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	var id int32
	err := pg.conn.DB.QueryRow(query, idChofer, calificacionEstrellas, comentario, fecha).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error al insertar feedback: %v", err)
	}
	log.Printf("[Feedback/PostgreSQL] Feedback creado: ID=%d, Chofer=%d, Estrellas=%d", id, idChofer, calificacionEstrellas)
	return id, nil
}

// GetFeedbackByID busca una reseña por su ID primario.
func (pg *PostgreSQL) GetFeedbackByID(id int32) (*domain.Feedback, error) {
	query := `
		SELECT id, id_chofer, calificacion_estrellas, comentario, fecha
		FROM feedback
		WHERE id = $1`

	row, err := pg.conn.FetchRow(query, id)
	if err != nil {
		return nil, fmt.Errorf("error al preparar consulta GetFeedbackByID: %v", err)
	}

	var f domain.Feedback
	if err := row.Scan(&f.ID, &f.IDChofer, &f.CalificacionEstrellas, &f.Comentario, &f.Fecha); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("feedback con ID=%d no encontrado", id)
		}
		return nil, fmt.Errorf("error al escanear feedback: %v", err)
	}
	return &f, nil
}

// GetFeedbackByChofer retorna todas las reseñas de un chofer específico.
func (pg *PostgreSQL) GetFeedbackByChofer(idChofer int32) ([]domain.Feedback, error) {
	query := `
		SELECT id, id_chofer, calificacion_estrellas, comentario, fecha
		FROM feedback
		WHERE id_chofer = $1
		ORDER BY fecha DESC`

	rows, err := pg.conn.FetchRows(query, idChofer)
	if err != nil {
		return nil, fmt.Errorf("error al obtener feedback del chofer %d: %v", idChofer, err)
	}
	defer rows.Close()
	return scanFeedback(rows)
}

// GetAllFeedback retorna todas las reseñas del sistema, ordenadas por fecha.
func (pg *PostgreSQL) GetAllFeedback() ([]domain.Feedback, error) {
	query := `
		SELECT id, id_chofer, calificacion_estrellas, comentario, fecha
		FROM feedback
		ORDER BY fecha DESC`

	rows, err := pg.conn.FetchRows(query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener todo el feedback: %v", err)
	}
	defer rows.Close()
	return scanFeedback(rows)
}

// DeleteFeedback elimina una reseña por su ID.
func (pg *PostgreSQL) DeleteFeedback(id int32) error {
	result, err := pg.conn.ExecutePreparedQuery(`DELETE FROM feedback WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("error al eliminar feedback ID=%d: %v", id, err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("feedback con ID=%d no encontrado para eliminar", id)
	}
	log.Printf("[Feedback/PostgreSQL] Feedback ID=%d eliminado", id)
	return nil
}

// scanFeedback es un helper privado para escanear múltiples filas de feedback.
func scanFeedback(rows *sql.Rows) ([]domain.Feedback, error) {
	var lista []domain.Feedback
	for rows.Next() {
		var f domain.Feedback
		if err := rows.Scan(&f.ID, &f.IDChofer, &f.CalificacionEstrellas, &f.Comentario, &f.Fecha); err != nil {
			return nil, fmt.Errorf("error al escanear feedback: %v", err)
		}
		lista = append(lista, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar feedback: %v", err)
	}
	return lista, nil
}

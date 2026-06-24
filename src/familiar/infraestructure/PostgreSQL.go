package infraestructure

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"neurodrive/src/config"
	"neurodrive/src/familiar/domain"
)

// PostgreSQL es el adaptador de infraestructura que implementa domain.IFamiliar.
type PostgreSQL struct {
	conn *config.Conn_PostgreSQL
}

// Verificación en tiempo de compilación.
var _ domain.IFamiliar = (*PostgreSQL)(nil)

// NewPostgreSQL inicializa el adaptador con el pool de conexiones compartido.
func NewPostgreSQL() domain.IFamiliar {
	conn := config.GetDBPool()
	if conn.Err != "" {
		log.Fatalf("[Familiar/PostgreSQL] Error al conectar: %v", conn.Err)
	}
	return &PostgreSQL{conn: conn}
}

// CreateFamiliar inserta un nuevo familiar y retorna el ID generado.
func (pg *PostgreSQL) CreateFamiliar(idChofer int32, nombre, telefonoEmergencia, tokenFirebasePush string) (int32, error) {
	query := `
		INSERT INTO familiares (id_chofer, nombre, telefono_emergencia, token_firebase_push)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	var id int32
	err := pg.conn.DB.QueryRow(query, idChofer, nombre, telefonoEmergencia, tokenFirebasePush).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error al insertar familiar: %v", err)
	}
	log.Printf("[Familiar/PostgreSQL] Familiar creado: ID=%d, Chofer=%d", id, idChofer)
	return id, nil
}

// GetFamiliarByID busca un familiar por su ID primario.
func (pg *PostgreSQL) GetFamiliarByID(id int32) (*domain.Familiar, error) {
	query := `
		SELECT id, id_chofer, nombre, telefono_emergencia, token_firebase_push
		FROM familiares
		WHERE id = $1`

	row, err := pg.conn.FetchRow(query, id)
	if err != nil {
		return nil, fmt.Errorf("error al preparar consulta GetFamiliarByID: %v", err)
	}

	var f domain.Familiar
	if err := row.Scan(&f.ID, &f.IDChofer, &f.Nombre, &f.TelefonoEmergencia, &f.TokenFirebasePush); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("familiar con ID=%d no encontrado", id)
		}
		return nil, fmt.Errorf("error al escanear familiar: %v", err)
	}
	return &f, nil
}

// GetFamiliaresByChofer retorna todos los familiares de un chofer.
func (pg *PostgreSQL) GetFamiliaresByChofer(idChofer int32) ([]domain.Familiar, error) {
	query := `
		SELECT id, id_chofer, nombre, telefono_emergencia, token_firebase_push
		FROM familiares
		WHERE id_chofer = $1
		ORDER BY id`

	rows, err := pg.conn.FetchRows(query, idChofer)
	if err != nil {
		return nil, fmt.Errorf("error al obtener familiares del chofer %d: %v", idChofer, err)
	}
	defer rows.Close()

	var lista []domain.Familiar
	for rows.Next() {
		var f domain.Familiar
		if err := rows.Scan(&f.ID, &f.IDChofer, &f.Nombre, &f.TelefonoEmergencia, &f.TokenFirebasePush); err != nil {
			return nil, fmt.Errorf("error al escanear familiar: %v", err)
		}
		lista = append(lista, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar familiares: %v", err)
	}
	return lista, nil
}

// UpdateFamiliar actualiza los datos de un familiar existente.
func (pg *PostgreSQL) UpdateFamiliar(id int32, nombre, telefonoEmergencia, tokenFirebasePush string) error {
	query := `
		UPDATE familiares
		SET nombre=$1, telefono_emergencia=$2, token_firebase_push=$3
		WHERE id=$4`

	result, err := pg.conn.ExecutePreparedQuery(query, nombre, telefonoEmergencia, tokenFirebasePush, id)
	if err != nil {
		return fmt.Errorf("error al actualizar familiar ID=%d: %v", id, err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("familiar con ID=%d no encontrado para actualizar", id)
	}
	return nil
}

// DeleteFamiliar elimina un familiar por su ID.
func (pg *PostgreSQL) DeleteFamiliar(id int32) error {
	result, err := pg.conn.ExecutePreparedQuery(`DELETE FROM familiares WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("error al eliminar familiar ID=%d: %v", id, err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("familiar con ID=%d no encontrado para eliminar", id)
	}
	log.Printf("[Familiar/PostgreSQL] Familiar ID=%d eliminado", id)
	return nil
}

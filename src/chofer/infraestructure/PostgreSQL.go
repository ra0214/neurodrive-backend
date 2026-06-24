package infraestructure

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"neurodrive/src/chofer/domain"
	"neurodrive/src/config"
)

// PostgreSQL es el adaptador de infraestructura que implementa domain.IChofer
// usando database/sql + lib/pq con placeholders nativos de PostgreSQL ($1, $2, ...).
type PostgreSQL struct {
	conn *config.Conn_PostgreSQL
}

// Verificación en tiempo de compilación: PostgreSQL debe implementar IChofer.
var _ domain.IChofer = (*PostgreSQL)(nil)

// NewPostgreSQL inicializa el adaptador con el pool de conexiones compartido.
func NewPostgreSQL() domain.IChofer {
	conn := config.GetDBPool()
	if conn.Err != "" {
		log.Fatalf("[Chofer/PostgreSQL] Error al conectar: %v", conn.Err)
	}
	return &PostgreSQL{conn: conn}
}

// CreateChofer inserta un nuevo chofer y retorna el ID generado por PostgreSQL.
func (pg *PostgreSQL) CreateChofer(idEmpresa int32, nombre, apellidos, numeroLicencia, telefono, estatus string) (int32, error) {
	query := `
		INSERT INTO choferes (id_empresa, nombre, apellidos, numero_licencia, telefono, estatus)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id`

	var id int32
	err := pg.conn.DB.QueryRow(query, idEmpresa, nombre, apellidos, numeroLicencia, telefono, estatus).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error al insertar chofer: %v", err)
	}
	log.Printf("[Chofer/PostgreSQL] Chofer creado: ID=%d, Nombre=%s %s", id, nombre, apellidos)
	return id, nil
}

// GetChoferByID busca un chofer por su ID primario.
func (pg *PostgreSQL) GetChoferByID(id int32) (*domain.Chofer, error) {
	query := `
		SELECT id, id_empresa, nombre, apellidos, numero_licencia, telefono, estatus
		FROM choferes
		WHERE id = $1`

	row, err := pg.conn.FetchRow(query, id)
	if err != nil {
		return nil, fmt.Errorf("error al preparar consulta GetChoferByID: %v", err)
	}

	var c domain.Chofer
	if err := row.Scan(&c.ID, &c.IDEmpresa, &c.Nombre, &c.Apellidos, &c.NumeroLicencia, &c.Telefono, &c.Estatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("chofer con ID=%d no encontrado", id)
		}
		return nil, fmt.Errorf("error al escanear chofer: %v", err)
	}
	return &c, nil
}

// GetAllChoferes retorna la lista completa de choferes.
func (pg *PostgreSQL) GetAllChoferes() ([]domain.Chofer, error) {
	query := `
		SELECT id, id_empresa, nombre, apellidos, numero_licencia, telefono, estatus
		FROM choferes
		ORDER BY id`

	rows, err := pg.conn.FetchRows(query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener choferes: %v", err)
	}
	defer rows.Close()
	return scanChoferes(rows)
}

// GetChoferesByEmpresa retorna los choferes pertenecientes a una empresa.
func (pg *PostgreSQL) GetChoferesByEmpresa(idEmpresa int32) ([]domain.Chofer, error) {
	query := `
		SELECT id, id_empresa, nombre, apellidos, numero_licencia, telefono, estatus
		FROM choferes
		WHERE id_empresa = $1
		ORDER BY id`

	rows, err := pg.conn.FetchRows(query, idEmpresa)
	if err != nil {
		return nil, fmt.Errorf("error al obtener choferes de empresa %d: %v", idEmpresa, err)
	}
	defer rows.Close()
	return scanChoferes(rows)
}

// UpdateChofer actualiza los datos editables de un chofer existente.
func (pg *PostgreSQL) UpdateChofer(id int32, nombre, apellidos, numeroLicencia, telefono, estatus string) error {
	query := `
		UPDATE choferes
		SET nombre=$1, apellidos=$2, numero_licencia=$3, telefono=$4, estatus=$5
		WHERE id=$6`

	result, err := pg.conn.ExecutePreparedQuery(query, nombre, apellidos, numeroLicencia, telefono, estatus, id)
	if err != nil {
		return fmt.Errorf("error al actualizar chofer ID=%d: %v", id, err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("chofer con ID=%d no encontrado para actualizar", id)
	}
	return nil
}

// DeleteChofer elimina un chofer por su ID.
func (pg *PostgreSQL) DeleteChofer(id int32) error {
	result, err := pg.conn.ExecutePreparedQuery(`DELETE FROM choferes WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("error al eliminar chofer ID=%d: %v", id, err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("chofer con ID=%d no encontrado para eliminar", id)
	}
	log.Printf("[Chofer/PostgreSQL] Chofer ID=%d eliminado", id)
	return nil
}

// scanChoferes es un helper privado para escanear múltiples filas de chofer.
func scanChoferes(rows *sql.Rows) ([]domain.Chofer, error) {
	var lista []domain.Chofer
	for rows.Next() {
		var c domain.Chofer
		if err := rows.Scan(&c.ID, &c.IDEmpresa, &c.Nombre, &c.Apellidos, &c.NumeroLicencia, &c.Telefono, &c.Estatus); err != nil {
			return nil, fmt.Errorf("error al escanear chofer: %v", err)
		}
		lista = append(lista, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar choferes: %v", err)
	}
	return lista, nil
}

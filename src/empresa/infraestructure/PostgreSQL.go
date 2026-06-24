package infraestructure

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"neurodrive/src/config"
	"neurodrive/src/empresa/domain"
)

// PostgreSQL es el adaptador de infraestructura que implementa domain.IEmpresa
// usando database/sql + lib/pq con placeholders nativos de PostgreSQL ($1, $2, ...).
type PostgreSQL struct {
	conn *config.Conn_PostgreSQL
}

// Verificación en tiempo de compilación: PostgreSQL debe implementar IEmpresa.
var _ domain.IEmpresa = (*PostgreSQL)(nil)

// NewPostgreSQL inicializa el adaptador y retorna la interfaz del dominio.
func NewPostgreSQL() domain.IEmpresa {
	conn := config.GetDBPool()
	if conn.Err != "" {
		log.Fatalf("[Empresa/PostgreSQL] Error al conectar a la BD: %v", conn.Err)
	}
	return &PostgreSQL{conn: conn}
}

// SaveEmpresa inserta una nueva empresa y retorna el ID generado por PostgreSQL.
// Usa RETURNING id en lugar de LastInsertId (no compatible con PostgreSQL en lib/pq).
func (pg *PostgreSQL) SaveEmpresa(nombreEmpresa, rfc, telefono, correo, passwordHash string) (int32, error) {
	query := `
		INSERT INTO empresas (nombre_empresa, rfc, telefono, correo, password_hash)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	var id int32
	err := pg.conn.DB.QueryRow(query, nombreEmpresa, rfc, telefono, correo, passwordHash).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error al registrar empresa: %v", err)
	}
	log.Printf("[Empresa/PostgreSQL] Empresa creada: ID=%d, Nombre=%s", id, nombreEmpresa)
	return id, nil
}

// GetEmpresaByCorreo busca una empresa por su correo electrónico.
// Incluye el password_hash para que el caso de uso de login pueda compararlo.
func (pg *PostgreSQL) GetEmpresaByCorreo(correo string) (*domain.Empresa, error) {
	query := `SELECT id, nombre_empresa, rfc, telefono, correo, password_hash FROM empresas WHERE correo = $1`
	row, err := pg.conn.FetchRow(query, correo)
	if err != nil {
		return nil, fmt.Errorf("error al ejecutar consulta por correo: %v", err)
	}

	var emp domain.Empresa
	if err := row.Scan(&emp.ID, &emp.NombreEmpresa, &emp.RFC, &emp.Telefono, &emp.Correo, &emp.PasswordHash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("empresa no encontrada")
		}
		return nil, fmt.Errorf("error al escanear empresa: %v", err)
	}
	return &emp, nil
}

// GetEmpresaByID busca una empresa por su ID primario.
func (pg *PostgreSQL) GetEmpresaByID(id int32) (*domain.Empresa, error) {
	query := `SELECT id, nombre_empresa, rfc, telefono, correo FROM empresas WHERE id = $1`
	row, err := pg.conn.FetchRow(query, id)
	if err != nil {
		return nil, fmt.Errorf("error al ejecutar consulta por ID: %v", err)
	}

	var emp domain.Empresa
	if err := row.Scan(&emp.ID, &emp.NombreEmpresa, &emp.RFC, &emp.Telefono, &emp.Correo); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("empresa con ID %d no encontrada", id)
		}
		return nil, fmt.Errorf("error al escanear empresa: %v", err)
	}
	return &emp, nil
}

// GetAllEmpresas retorna la lista completa de empresas (sin passwords).
func (pg *PostgreSQL) GetAllEmpresas() ([]domain.Empresa, error) {
	query := `SELECT id, nombre_empresa, rfc, telefono, correo FROM empresas ORDER BY id`
	rows, err := pg.conn.FetchRows(query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener empresas: %v", err)
	}
	defer rows.Close()

	var empresas []domain.Empresa
	for rows.Next() {
		var emp domain.Empresa
		if err := rows.Scan(&emp.ID, &emp.NombreEmpresa, &emp.RFC, &emp.Telefono, &emp.Correo); err != nil {
			return nil, fmt.Errorf("error al escanear fila de empresa: %v", err)
		}
		empresas = append(empresas, emp)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error al iterar filas: %v", err)
	}
	return empresas, nil
}

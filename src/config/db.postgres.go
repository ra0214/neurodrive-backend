package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// Conn_PostgreSQL encapsula la conexión a PostgreSQL y el estado de error de configuración.
type Conn_PostgreSQL struct {
	DB  *sql.DB
	Err string
}

// GetDBPool carga las variables de entorno y retorna un pool de conexiones a PostgreSQL.
func GetDBPool() *Conn_PostgreSQL {
	errMsg := ""

	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("[Config] Error al cargar el archivo .env: %v", err)
	}

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	// Formato DSN de lib/pq para PostgreSQL
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, pass, dbName,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		errMsg = fmt.Sprintf("error al abrir la conexión a PostgreSQL: %v", err)
		return &Conn_PostgreSQL{Err: errMsg}
	}

	db.SetMaxOpenConns(15)
	db.SetMaxIdleConns(5)

	if err := db.Ping(); err != nil {
		db.Close()
		errMsg = fmt.Sprintf("error al verificar la conexión a PostgreSQL: %v", err)
		return &Conn_PostgreSQL{Err: errMsg}
	}

	log.Println("[Config] Conexión a PostgreSQL establecida correctamente.")
	return &Conn_PostgreSQL{DB: db}
}

// GetDBConnection es un helper que retorna directamente el *sql.DB o un error.
func GetDBConnection() (*sql.DB, error) {
	conn := GetDBPool()
	if conn.Err != "" {
		return nil, fmt.Errorf("error en la conexión a la base de datos: %s", conn.Err)
	}
	return conn.DB, nil
}

// ExecutePreparedQuery ejecuta una sentencia SQL de escritura (INSERT, UPDATE, DELETE).
// Usa placeholders de PostgreSQL ($1, $2, ...).
func (conn *Conn_PostgreSQL) ExecutePreparedQuery(query string, values ...interface{}) (sql.Result, error) {
	stmt, err := conn.DB.Prepare(query)
	if err != nil {
		return nil, fmt.Errorf("error al preparar la consulta: %v", err)
	}
	defer stmt.Close()

	result, err := stmt.Exec(values...)
	if err != nil {
		return nil, fmt.Errorf("error al ejecutar la consulta preparada: %v", err)
	}
	return result, nil
}

// FetchRows ejecuta un SELECT que retorna múltiples filas.
func (conn *Conn_PostgreSQL) FetchRows(query string, values ...interface{}) (*sql.Rows, error) {
	rows, err := conn.DB.Query(query, values...)
	if err != nil {
		return nil, fmt.Errorf("error al ejecutar la consulta SELECT: %v", err)
	}
	return rows, nil
}

// FetchRow ejecuta un SELECT que retorna una sola fila.
func (conn *Conn_PostgreSQL) FetchRow(query string, args ...interface{}) (*sql.Row, error) {
	stmt, err := conn.DB.Prepare(query)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()
	return stmt.QueryRow(args...), nil
}

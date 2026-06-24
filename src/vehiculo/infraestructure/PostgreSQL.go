package infraestructure

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"neurodrive/src/config"
	"neurodrive/src/vehiculo/domain"
)

type PostgreSQL struct{ conn *config.Conn_PostgreSQL }

var _ domain.IVehiculo = (*PostgreSQL)(nil)

func NewPostgreSQL() domain.IVehiculo {
	conn := config.GetDBPool()
	if conn.Err != "" {
		log.Fatalf("[Vehiculo/PostgreSQL] Error al conectar: %v", conn.Err)
	}
	return &PostgreSQL{conn: conn}
}

func (pg *PostgreSQL) CreateVehiculo(idEmpresa int32, placas, numeroEconomico, modelo, marca string) (int32, error) {
	query := `INSERT INTO vehiculos (id_empresa, placas, numero_economico, modelo, marca)
	          VALUES ($1, $2, $3, $4, $5) RETURNING id`
	var id int32
	err := pg.conn.DB.QueryRow(query, idEmpresa, placas, numeroEconomico, modelo, marca).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error al insertar vehículo: %v", err)
	}
	return id, nil
}

func (pg *PostgreSQL) GetVehiculoByID(id int32) (*domain.Vehiculo, error) {
	query := `SELECT id, id_empresa, placas, numero_economico, modelo, marca FROM vehiculos WHERE id = $1`
	row, err := pg.conn.FetchRow(query, id)
	if err != nil {
		return nil, err
	}
	var v domain.Vehiculo
	if err := row.Scan(&v.ID, &v.IDEmpresa, &v.Placas, &v.NumeroEconomico, &v.Modelo, &v.Marca); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("vehículo ID=%d no encontrado", id)
		}
		return nil, err
	}
	return &v, nil
}

func (pg *PostgreSQL) GetAllVehiculos() ([]domain.Vehiculo, error) {
	query := `SELECT id, id_empresa, placas, numero_economico, modelo, marca FROM vehiculos ORDER BY id`
	rows, err := pg.conn.FetchRows(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanVehiculos(rows)
}

func (pg *PostgreSQL) GetVehiculosByEmpresa(idEmpresa int32) ([]domain.Vehiculo, error) {
	query := `SELECT id, id_empresa, placas, numero_economico, modelo, marca FROM vehiculos WHERE id_empresa = $1 ORDER BY id`
	rows, err := pg.conn.FetchRows(query, idEmpresa)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanVehiculos(rows)
}

func (pg *PostgreSQL) UpdateVehiculo(id int32, placas, numeroEconomico, modelo, marca string) error {
	query := `UPDATE vehiculos SET placas=$1, numero_economico=$2, modelo=$3, marca=$4 WHERE id=$5`
	_, err := pg.conn.ExecutePreparedQuery(query, placas, numeroEconomico, modelo, marca, id)
	return err
}

func (pg *PostgreSQL) DeleteVehiculo(id int32) error {
	_, err := pg.conn.ExecutePreparedQuery(`DELETE FROM vehiculos WHERE id=$1`, id)
	return err
}

func scanVehiculos(rows *sql.Rows) ([]domain.Vehiculo, error) {
	var lista []domain.Vehiculo
	for rows.Next() {
		var v domain.Vehiculo
		if err := rows.Scan(&v.ID, &v.IDEmpresa, &v.Placas, &v.NumeroEconomico, &v.Modelo, &v.Marca); err != nil {
			return nil, fmt.Errorf("error al escanear vehículo: %v", err)
		}
		lista = append(lista, v)
	}
	return lista, rows.Err()
}

package infraestructure

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"neurodrive/src/config"
	"neurodrive/src/dispositivo/domain"
)

type PostgreSQL struct{ conn *config.Conn_PostgreSQL }

var _ domain.IDispositivo = (*PostgreSQL)(nil)

func NewPostgreSQL() domain.IDispositivo {
	conn := config.GetDBPool()
	if conn.Err != "" {
		log.Fatalf("[Dispositivo/PostgreSQL] Error: %v", conn.Err)
	}
	return &PostgreSQL{conn: conn}
}

func (pg *PostgreSQL) CreateDispositivo(idVehiculo int32, mac, tokenMqtt, estatus string) (int32, error) {
	query := `INSERT INTO dispositivos (id_vehiculo, numero_serie_mac, token_auth_mqtt, estatus)
	          VALUES ($1, $2, $3, $4) RETURNING id`
	var id int32
	err := pg.conn.DB.QueryRow(query, idVehiculo, mac, tokenMqtt, estatus).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("error al insertar dispositivo: %v", err)
	}
	return id, nil
}

func (pg *PostgreSQL) GetDispositivoByID(id int32) (*domain.Dispositivo, error) {
	query := `SELECT id, id_vehiculo, numero_serie_mac, token_auth_mqtt, estatus FROM dispositivos WHERE id = $1`
	row, err := pg.conn.FetchRow(query, id)
	if err != nil {
		return nil, err
	}
	var d domain.Dispositivo
	if err := row.Scan(&d.ID, &d.IDVehiculo, &d.NumeroSerieMac, &d.TokenAuthMqtt, &d.Estatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("dispositivo ID=%d no encontrado", id)
		}
		return nil, err
	}
	return &d, nil
}

func (pg *PostgreSQL) GetDispositivosByVehiculo(idVehiculo int32) ([]domain.Dispositivo, error) {
	rows, err := pg.conn.FetchRows(
		`SELECT id, id_vehiculo, numero_serie_mac, token_auth_mqtt, estatus FROM dispositivos WHERE id_vehiculo = $1`,
		idVehiculo,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var lista []domain.Dispositivo
	for rows.Next() {
		var d domain.Dispositivo
		if err := rows.Scan(&d.ID, &d.IDVehiculo, &d.NumeroSerieMac, &d.TokenAuthMqtt, &d.Estatus); err != nil {
			return nil, err
		}
		lista = append(lista, d)
	}
	return lista, rows.Err()
}

func (pg *PostgreSQL) GetDispositivoByMac(mac string) (*domain.Dispositivo, error) {
	row, err := pg.conn.FetchRow(
		`SELECT id, id_vehiculo, numero_serie_mac, token_auth_mqtt, estatus FROM dispositivos WHERE numero_serie_mac = $1`,
		mac,
	)
	if err != nil {
		return nil, err
	}
	var d domain.Dispositivo
	if err := row.Scan(&d.ID, &d.IDVehiculo, &d.NumeroSerieMac, &d.TokenAuthMqtt, &d.Estatus); err != nil {
		return nil, err
	}
	return &d, nil
}

func (pg *PostgreSQL) UpdateEstatus(id int32, estatus string) error {
	_, err := pg.conn.ExecutePreparedQuery(`UPDATE dispositivos SET estatus=$1 WHERE id=$2`, estatus, id)
	return err
}

func (pg *PostgreSQL) DeleteDispositivo(id int32) error {
	_, err := pg.conn.ExecutePreparedQuery(`DELETE FROM dispositivos WHERE id=$1`, id)
	return err
}

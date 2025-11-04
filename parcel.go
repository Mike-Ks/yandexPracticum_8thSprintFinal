package main

import (
	"database/sql"
	"errors"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
	res, err := s.db.Exec("INSERT INTO parcel (client, status, address, created_at) VALUES (:client, :status, :address, :created_at)",
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt))
	if err != nil {
		return 0, err
	}
	// верните идентификатор последней добавленной записи
	id, err := res.LastInsertId()
	if err != nil || id == 0 {
		return 0, err
	}
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	row := s.db.QueryRow("SELECT number, client, status, address, created_at FROM parcel WHERE number = :number", sql.Named("number", number))
	p := Parcel{}

	// заполните объект Parcel данными из таблицы
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return Parcel{}, err
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	rows, err := s.db.Query("select number, client, status, address, created_at from parcel where client = :client", sql.Named("client", client))
	var res []Parcel
	if err != nil {
		return []Parcel{}, err
	}
	defer rows.Close()
	// заполните срез Parcel данными из таблицы
	for rows.Next() {
		line := Parcel{}
		err = rows.Scan(&line.Number, &line.Client, &line.Status, &line.Address, &line.CreatedAt)
		if err != nil {
			return []Parcel{}, err
		}
		res = append(res, line)
	}
	if err := rows.Err(); err != nil {
		return []Parcel{}, err
	}
	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	_, err := s.db.Exec("UPDATE parcel SET status = :status WHERE number = :number",
		sql.Named("status", status),
		sql.Named("number", number))

	return err
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// сначала проверка значения статуса == registered
	var scannedStatus string
	err := s.db.QueryRow("select status from parcel where number = :number", sql.Named("number", number)).Scan(&scannedStatus)
	if err != nil {
		return err
	}
	if scannedStatus == ParcelStatusRegistered {
		_, err = s.db.Exec("UPDATE parcel SET address = :address WHERE number = :number",
			sql.Named("address", address),
			sql.Named("number", number))

		return err //здесь был return nil, который подразумевается, если err == nil
	} else {
		return errors.New("error: status does not allow changing address")
	}
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	// сначала проверка значения статуса == registered
	var scannedStatus string
	err := s.db.QueryRow("select status from parcel where number = :number", sql.Named("number", number)).Scan(&scannedStatus)
	if err != nil {
		return err
	}
	if scannedStatus == ParcelStatusRegistered {
		_, err = s.db.Exec("delete from parcel WHERE number = :number", sql.Named("number", number))
		return err //здесь был return nil, который подразумевается, если err == nil
	} else {
		return errors.New("error: status does not allow deleting")
	}
}

package main

import (
	"database/sql"
	"errors"
	"fmt"

	_ "modernc.org/sqlite"
)

// константы статуса посылоcheck
const (
	ParcelStatusRegistered = "registered"
	ParcelStatusSent       = "sent"
	ParcelStatusDelivered  = "delivered"
)

// Структура парсель равная одной посылке
type Parcel struct {
	Number    int
	Client    int
	Status    string
	Address   string
	CreatedAt string
}

// реализация хранилища SQLite
type ParcelStore struct {
	db *sql.DB
}

// функция создаёт и возвращает инстанс хранилища
func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

// добавление посылки в бд
func (s ParcelStore) Add(p Parcel) (int, error) {
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p
	query := fmt.Sprintf(
		"INSERT INTO parcel (client, status, address, created_at) VALUES (%d, '%s', '%s', '%s')",
		p.Client, p.Status, p.Address, p.CreatedAt,
	)
	result, err := s.db.Exec(query)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	// верните идентификатор последней добавленной записи
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	var p Parcel // пустая строка
	// здесь из таблицы должна вернуться только одна строка

	query := fmt.Sprintf("SELECT number, client, status, address, created_at FROM parcel WHERE number = %d", number)

	row := s.db.QueryRow(query)
	// заполните объект Parcel данными из таблицы
	//p := Parcel{}
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		return p, err
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	// заполните срез Parcel данными из таблицы
	var res []Parcel

	query := fmt.Sprintf("SELECT number, client, status, address, created_at FROM parcel WHERE client = %d", client)

	// запрос для нескольких строк
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// проходим по всем строкам результата
	for rows.Next() {
		var p Parcel
		err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		res = append(res, p)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}
	// возврат среза посылок и нил
	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	query := fmt.Sprintf("UPDATE parcel SET status = '%s' WHERE number = %d", status, number)

	// UPDATE запрос
	_, err := s.db.Exec(query)
	if err != nil {
		return err
	}

	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	var currentStatus string

	// статус посылки
	statusQuery := fmt.Sprintf("SELECT status FROM parcel WHERE number = %d", number)
	row := s.db.QueryRow(statusQuery)
	err := row.Scan(&currentStatus)
	if err != nil {
		return err
	}

	// проверка статуса registered
	if currentStatus != ParcelStatusRegistered {
		return errors.New("Адрес изменить нельзя")
	}

	// статус registered!
	updateQuery := fmt.Sprintf("UPDATE parcel SET address = '%s' WHERE number = %d", address, number)
	_, err = s.db.Exec(updateQuery)
	if err != nil {
		return err
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	var currentStatus string

	// статус посылки
	statusQuery := fmt.Sprintf("SELECT status FROM parcel WHERE number = %d", number)
	row := s.db.QueryRow(statusQuery)
	err := row.Scan(&currentStatus)
	if err != nil {
		return err
	}

	// проверка статуса registered
	if currentStatus != ParcelStatusRegistered {
		return errors.New("Посылку удалить нельзя")
	}

	// статус подходит = удаляем посылку
	deleteQuery := fmt.Sprintf("DELETE FROM parcel WHERE number = %d", number)
	_, err = s.db.Exec(deleteQuery)
	if err != nil {
		return err
	}

	return nil
}

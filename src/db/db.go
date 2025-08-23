package db

import (
	"database/sql"
	"fmt"
	"main/src/env"

	_ "github.com/lib/pq"
)

func Connect() (*Store, error) {
	connString := fmt.Sprintf(
		"host=%s port=%s user=%s dbname=%s sslmode=disable",
		env.GetOrPanic("DB_HOST"),
		env.GetOrPanic("DB_PORT"),
		env.GetOrPanic("DB_USER"),
		env.GetOrPanic("DB_NAME"))
	if passwrod, err := env.Get("DB_PASSWORD"); err != nil && passwrod != "" {
		connString += fmt.Sprintf(" password=%s", passwrod)
	}
	db, err := sql.Open("postgres", connString)
	if err != nil {
		return &Store{}, fmt.Errorf("unable to open the database: %v", err)
	}
	err = db.Ping()
	if err != nil {
		return &Store{}, fmt.Errorf("error while pinging the database: %v", err)
	}
	store, err := NewStore(db)
	if err != nil {
		return &Store{}, err
	}
	return store, nil
}

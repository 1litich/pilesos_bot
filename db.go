package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var db *sql.DB

func DataBase() {
	var err error
	connStr := os.Getenv("DATABASE_URL")

	db, err = sql.Open("pgx", connStr)

	if err != nil {
		fmt.Println("Ошибка настроек подключения:", err)
		os.Exit(1)
	}

	err = db.Ping()

	if err != nil {
		fmt.Println("Сервер бд недоступен!", err)
		os.Exit(1)
	}

	queryCreateTable := `CREATE TABLE IF NOT EXISTS vacuum_status (
	id SERIAL PRIMARY KEY,
	status TEXT,
	fault INTEGER);`

	_, err = db.Exec(queryCreateTable)
}

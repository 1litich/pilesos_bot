package main

import (
	"database/sql"
	"fmt"
	"log"
)

func dobav(db *sql.DB, fal float64, stat string) {
	var status string
	var fault int
	querySelectStAndFaul := "SELECT status, fault FROM vacuum_status ORDER BY id DESC LIMIT 1" //КОРОЧЕ ШЛЯПА КОТОРАЯ СОРТИРУЕТ ВСЕ ID ОТ СТАРЫХ К НОВЫМ И LIMIT 1 БЕРЕТ САМУЮ ВЕРХНЮЮ, Т.Е САМУЮ НОВУЮ

	err := db.QueryRow(querySelectStAndFaul).Scan(&status, &fault)

	if err != nil {
		log.Println(err)
	}

	if status == stat && fault == int(fal) {
		fmt.Println("ДЕЛАТЬ НЕЧЕ")
		return
	}

	queryInsertSave := "INSERT INTO vacuum_status (status, fault) VALUES ($1,$2)"

	_, err = db.Exec(queryInsertSave, stat, fal)

	var forAI string
	if int(fal) > 0 {
		forAI = fmt.Sprintf("Пылесос застрял или сломался! Код ошибки %d", int(fal))
	} else {
		forAI = "Cтатус уборки изменился на: " + stat
	}

	textForTg := generateText(forAI)
	//	fmt.Println("Текст для ТГ:", textForTg)
	tgstart(textForTg)
}

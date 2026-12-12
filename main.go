package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/tuya/tuya-connector-go/connector"
	"github.com/tuya/tuya-connector-go/connector/env"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("Файл .env не найден, читаем системные переменные")
	}

	DataBase()

	defer db.Close()

	connector.InitWithOptions(
		env.WithApiHost(os.Getenv("TUYA_HOST")),
		env.WithMsgHost("ssl://mqe.tuyaeu.com:8285"),
		env.WithAccessID(os.Getenv("TUYA_ACCESS_ID")),
		env.WithAccessKey(os.Getenv("TUYA_ACCESS_KEY")),
	)

	deviceID := os.Getenv("TUYA_DEVICE_ID")
	url := fmt.Sprintf("/v2.0/cloud/thing/%s/shadow/properties", deviceID)

	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w,"Работает!")
			})
		http.ListenAndServe(":"+port, nil)
	}()
	for {
		var resp map[string]any
		err := connector.MakeGetRequest(
			context.Background(),
			connector.WithAPIUri(url),
			connector.WithResp(&resp),
		)
		if err != nil {
			log.Printf("Ошибка запроса: %v", err)
			time.Sleep(2 * time.Minute)
			continue
		}

		fal, stat := pars(resp)
		dobav(db, fal, stat)

		time.Sleep(2 * time.Minute)
	}
}

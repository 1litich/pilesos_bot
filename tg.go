package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/mymmrac/telego"
)

func tgstart(aiResp string) {
	adminID, err := strconv.ParseInt(os.Getenv("ADMIN_ID"), 10, 64)

	if err != nil {
		log.Println("Неверный ADMIN_ID:", err)
		return
	}

	botToken := os.Getenv("TOKEN")

	bot, err := telego.NewBot(botToken, telego.WithDefaultDebugLogger())
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	_, err = bot.SendMessage(context.Background(), &telego.SendMessageParams{
		ChatID: telego.ChatID{ID: adminID},
		Text:   aiResp,
	})

	if err != nil {
		log.Println("Ошибка ТГ:", err)
	}

}

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type aiMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type aiRequest struct {
	Model    string      `json:"model"`
	Messages []aiMessage `json:"messages"` // история сообщений
}

type aiResponse struct {
	Choices []struct {
		Message aiMessage `json:"message"`
	} `json:"choices"`
}

func generateText(event string) string {
	apiKey := os.Getenv("GROQ_API_KEY")
	url := "https://api.groq.com/openai/v1/chat/completions"

	reqBody := aiRequest{
		Model: "openai/gpt-oss-120b",
		Messages: []aiMessage{
			{
				Role:    "system",
				Content: "Ты саркастичный и ленивый робот-пылесос Haier. Пиши короткие (1-2 предложения), смешные уведомления хозяину в Telegram на русском языке от первого лица. Без лишних вступлений.",
			},
			{
				Role:    "user",
				Content: "Событие: " + event,
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		log.Println("Ошибка groq:", err)
		return "Пылесос: " + event //Если токены закончатся или грок упадет, чтоб в тг чисто базовый ответ прилетел
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("Ошибка groq:", err)
		return "Пылесос: " + event
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey) //пропуск/ api ключ грока

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Println("Ошибка groq:", err)
		return "Пылесос: " + event
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("Ошибка groq:", err)
		return "Пылесос: " + event
	}

	var aiResp aiResponse
	if err := json.Unmarshal(body, &aiResp); err != nil || len(aiResp.Choices) == 0 {
		log.Println("Ошибка groq:", err)
		return "Пылесос: " + event
	}

	return aiResp.Choices[0].Message.Content
}

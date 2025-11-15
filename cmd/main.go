package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {

	logger := log.New(os.Stdout, "SERVER: ", log.Ldate|log.Ltime)

	srv := server.NewServer(logger)
	logger.Println("Сервер запущен на http://localhost:8080")

	err := srv.ListenAndServe()
	if err != nil {
		logger.Fatal("Ошибка сервера:", err)
	}
}

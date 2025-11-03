package main

import (
	"log"

	"github.com/adityarifqyfauzan/fishit-autoclicker/internal/app"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}
	app.Run()
}

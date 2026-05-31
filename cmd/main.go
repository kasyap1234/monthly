package main

import (
	"log"

	"monthly/app"
	"monthly/internal/config"

	"github.com/joho/godotenv"
)

const configPath = "internal/config/config.yaml"

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file loaded")
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatal(err)
	}

	application := app.NewApp(cfg)
	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}



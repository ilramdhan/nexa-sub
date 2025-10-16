package main

import (
	"log"
	"nexa-sub/backend/internal/config"
	"nexa-sub/backend/internal/database"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	database.ConnectDB(cfg)

	database.MigrateDB()

	log.Println("Initialization complete. Database connected and migrated.")
	log.Println("Ready to start the server...")
}

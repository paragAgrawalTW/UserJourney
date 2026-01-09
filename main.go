package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	connString := os.Getenv("DB_CONNECTION_STRING")
	if connString == "" {
		log.Fatal("DB_CONNECTION_STRING environment variable is required")
	}

	if err := InitDB(connString); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer CloseDB()

	app := fiber.New(fiber.Config{
		AppName: "Onboarding API",
	})

	app.Use(logger.New())

	api := app.Group("/api")
	journey := api.Group("/journey")

	journey.Post("/start", StartJourneyHandler)
	journey.Post("/pan", SubmitPANHandler)
	journey.Post("/dob", SubmitDOBHandler)
	journey.Post("/address", SubmitAddressHandler)
	journey.Get("/:mobile", GetJourneyStatusHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting server on port %s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

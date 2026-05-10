package main

import (
	"log"
	"strings"

	"ocr-backend/config"
	"ocr-backend/database"
	"ocr-backend/handlers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, reading from environment")
	}
	config.Load()
	database.Connect()

	r := gin.Default()

	origins := strings.Split(config.C.AllowedOrigins, ",")
	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}
	r.Use(cors.New(cors.Config{
		AllowOrigins: origins,
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type"},
	}))

	r.GET("/health", handlers.Health)
	r.POST("/ocr/scan", handlers.Scan)
	r.GET("/ocr/history", handlers.History)

	log.Printf("server running on :%s", config.C.AppPort)
	if err := r.Run(":" + config.C.AppPort); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

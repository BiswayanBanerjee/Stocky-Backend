package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"stocky-backend/internal/handlers"
	"stocky-backend/internal/service"
	"stocky-backend/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 1️⃣ Load .env file from either root or cmd/server
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("⚠️  Could not load ../.env — trying local .env")
		if err2 := godotenv.Load(".env"); err2 != nil {
			log.Println("⚠️  No .env file found; using system environment variables.")
		}
	}

	// 2️⃣ Read environment variables
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("❌ DATABASE_URL not set in environment or .env file")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 3️⃣ Connect to Postgres
	db, err := store.ConnectDB(dbURL)
	if err != nil {
		log.Fatalf("❌ DB connect error: %v", err)
	}
	defer db.Close()

	fmt.Println("✅ Connected to PostgreSQL successfully!")

	// 4️⃣ Initialize service and handlers
	svc := service.NewService(db)
	h := handlers.NewHandler(svc)

	// 5️⃣ Setup Gin router
	r := gin.Default()

	// Health route
	r.GET("/health", func(c *gin.Context) {
		if err := db.Ping(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "DB not reachable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "OK", "database": "connected"})
	})

	// Main APIs
	r.POST("/reward", h.PostReward)
	r.GET("/today-stocks/:userId", h.GetTodayStocks)
	r.GET("/historical-inr/:userId", h.GetHistoricalINR)
	r.GET("/stats/:userId", h.GetUserStats)

	// 6️⃣ Start server
	fmt.Printf("🚀 Server running on port %s\n", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("❌ Failed to start server: %v", err)
	}
}

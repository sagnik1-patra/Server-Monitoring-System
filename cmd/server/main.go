package main

import (
	"log"
	"net/http"
	"server-monitoring/internal/config"
	"server-monitoring/internal/database"
	"server-monitoring/internal/handlers"
	"server-monitoring/internal/services"
	"server-monitoring/internal/websocket"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Load Configuration
	config.LoadConfig()

	// 2. Initialize Database
	database.InitDB()

	// 3. Initialize WebSocket Hub
	hub := websocket.NewHub()
	go hub.Run()

	// 4. Start Background Workers
	go metricsWorker(hub)
	go dockerWorker(hub)

	// 5. Setup Router
	r := gin.Default()

	// Serve Static Files
	r.Static("/assets", "./ui/assets")
	r.LoadHTMLFiles("./ui/index.html")
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	// WebSocket Endpoint
	r.GET("/ws", func(c *gin.Context) {
		hub.ServeWs(c.Writer, c.Request)
	})

	// API Routes
	api := r.Group("/api")
	{
		api.GET("/health", handlers.GetHealth)
		api.GET("/metrics", handlers.GetMetrics)
		api.GET("/logs", handlers.GetLogs)
		api.GET("/containers", handlers.GetContainers)
		api.POST("/alerts/test", handlers.TestAlert)
		api.GET("/alerts/history", handlers.GetAlertHistory)
	}

	// 6. Start Server
	log.Printf("Server starting on port %s...", config.AppConfig.Port)
	if err := r.Run(":" + config.AppConfig.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func metricsWorker(hub *websocket.Hub) {
	ticker := time.NewTicker(time.Duration(config.AppConfig.MetricsCollectionInterval) * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		metric, err := services.GetSystemMetrics()
		if err != nil {
			log.Printf("Metrics worker error: %v", err)
			continue
		}

		// Store in DB
		database.DB.Create(&metric)

		// Check Thresholds & Alert
		services.CheckThresholds(metric)

		// Broadcast to UI
		hub.Broadcast(metric)
	}
}

func dockerWorker(hub *websocket.Hub) {
	ticker := time.NewTicker(time.Duration(config.AppConfig.ContainerCheckInterval) * time.Second)
	defer ticker.Stop()

	var previousStates map[string]string

	for range ticker.C {
		containers, err := services.GetDockerContainers()
		if err != nil {
			log.Printf("Docker worker error: %v", err)
			continue
		}

		// Check for status changes (stopped containers)
		alerts, currentStates := services.CheckContainerStatusChanges(previousStates)
		previousStates = currentStates

		for _, msg := range alerts {
			services.SendTelegramAlert(msg, "critical", "DOCKER")
		}

		// Broadcast current container list to UI
		hub.Broadcast(containers)
	}
}

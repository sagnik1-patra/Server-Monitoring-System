package handlers

import (
	"net/http"
	"server-monitoring/internal/database"
	"server-monitoring/internal/models"
	"server-monitoring/internal/services"

	"github.com/gin-gonic/gin"
)

func GetHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "Server Monitoring System is active"})
}

func GetMetrics(c *gin.Context) {
	var metrics []models.Metric
	database.DB.Order("created_at desc").Limit(50).Find(&metrics)
	c.JSON(http.StatusOK, metrics)
}

func GetContainers(c *gin.Context) {
	containers, err := services.GetDockerContainers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, containers)
}

func GetLogs(c *gin.Context) {
	filter := c.Query("level")
	logs, err := services.GetRecentLogs(100, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, logs)
}

func GetAlertHistory(c *gin.Context) {
	var alerts []models.Alert
	database.DB.Order("created_at desc").Limit(50).Find(&alerts)
	c.JSON(http.StatusOK, alerts)
}

func TestAlert(c *gin.Context) {
	services.SendTelegramAlert("This is a test alert from the Monitoring System", "info", "TEST")
	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Test alert sent"})
}

package services

import (
	"fmt"
	"log"
	"server-monitoring/internal/config"
	"server-monitoring/internal/database"
	"server-monitoring/internal/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func SendTelegramAlert(message string, level string, alertType string) {
	// Store in DB first
	alert := models.Alert{
		Type:    alertType,
		Message: message,
		Level:   level,
	}
	database.DB.Create(&alert)

	// Send to Telegram if configured
	if config.AppConfig.TelegramToken == "" || config.AppConfig.TelegramChatID == 0 {
		log.Printf("Telegram not configured. Alert: %s", message)
		return
	}

	bot, err := tgbotapi.NewBotAPI(config.AppConfig.TelegramToken)
	if err != nil {
		log.Printf("Telegram error: %v", err)
		return
	}

	msg := tgbotapi.NewMessage(config.AppConfig.TelegramChatID, fmt.Sprintf("🚨 *SERVER ALERT (%s)* 🚨\n\n%s", level, message))
	msg.ParseMode = "Markdown"
	
	_, err = bot.Send(msg)
	if err != nil {
		log.Printf("Failed to send telegram message: %v", err)
	}
}

func CheckThresholds(m models.Metric) {
	if m.CPUUsage > config.AppConfig.CPUThreshold {
		SendTelegramAlert(fmt.Sprintf("High CPU Usage: %.2f%%", m.CPUUsage), "critical", "CPU")
	}
	if m.RAMUsage > config.AppConfig.RAMThreshold {
		SendTelegramAlert(fmt.Sprintf("High RAM Usage: %.2f%%", m.RAMUsage), "critical", "RAM")
	}
	if m.DiskUsage > config.AppConfig.DiskThreshold {
		SendTelegramAlert(fmt.Sprintf("High Disk Usage: %.2f%%", m.DiskUsage), "warning", "DISK")
	}
}

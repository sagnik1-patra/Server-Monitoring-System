package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                      string
	DBPath                    string
	TelegramToken             string
	TelegramChatID            int64
	CPUThreshold              float64
	RAMThreshold              float64
	DiskThreshold             float64
	MetricsCollectionInterval int
	ContainerCheckInterval    int
}

var AppConfig *Config

func LoadConfig() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	AppConfig = &Config{
		Port:                      getEnv("PORT", "8080"),
		DBPath:                    getEnv("DB_PATH", "monitoring.db"),
		TelegramToken:             getEnv("TELEGRAM_BOT_TOKEN", ""),
		TelegramChatID:            getEnvAsInt64("TELEGRAM_CHAT_ID", 0),
		CPUThreshold:              getEnvAsFloat("CPU_THRESHOLD", 80.0),
		RAMThreshold:              getEnvAsFloat("RAM_THRESHOLD", 85.0),
		DiskThreshold:             getEnvAsFloat("DISK_THRESHOLD", 90.0),
		MetricsCollectionInterval: getEnvAsInt("METRICS_COLLECTION_INTERVAL", 5),
		ContainerCheckInterval:    getEnvAsInt("CONTAINER_CHECK_INTERVAL", 10),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	str := getEnv(key, "")
	if value, err := strconv.Atoi(str); err == nil {
		return value
	}
	return fallback
}

func getEnvAsInt64(key string, fallback int64) int64 {
	str := getEnv(key, "")
	if value, err := strconv.ParseInt(str, 10, 64); err == nil {
		return value
	}
	return fallback
}

func getEnvAsFloat(key string, fallback float64) float64 {
	str := getEnv(key, "")
	if value, err := strconv.ParseFloat(str, 64); err == nil {
		return value
	}
	return fallback
}

package models

import (
	"time"

	"gorm.io/gorm"
)

type Metric struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CPUUsage  float64   `json:"cpu_usage"`
	RAMUsage  float64   `json:"ram_usage"`
	DiskUsage float64   `json:"disk_usage"`
	Uptime    uint64    `json:"uptime"`
	CreatedAt time.Time `json:"created_at"`
}

type Alert struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Type      string    `json:"type"` // e.g., "CPU", "RAM", "DOCKER"
	Message   string    `json:"message"`
	Level     string    `json:"level"` // "warning", "critical"
	CreatedAt time.Time `json:"created_at"`
}

type ContainerHistory struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ContainerID string    `json:"container_id"`
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	CPUUsage    float64   `json:"cpu_usage"`
	RAMUsage    float64   `json:"ram_usage"`
	CreatedAt   time.Time `json:"created_at"`
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&Metric{}, &Alert{}, &ContainerHistory{})
}

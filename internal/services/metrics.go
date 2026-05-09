package services

import (
	"log"
	"server-monitoring/internal/models"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
)

func GetSystemMetrics() (models.Metric, error) {
	// CPU usage
	cpuPercent, err := cpu.Percent(time.Second, false)
	if err != nil {
		log.Printf("Error getting CPU usage: %v", err)
		return models.Metric{}, err
	}

	// Memory usage
	vMem, err := mem.VirtualMemory()
	if err != nil {
		log.Printf("Error getting RAM usage: %v", err)
		return models.Metric{}, err
	}

	// Disk usage
	dUsage, err := disk.Usage("/")
	if err != nil {
		log.Printf("Error getting disk usage: %v", err)
		return models.Metric{}, err
	}

	// Uptime
	uptime, err := host.Uptime()
	if err != nil {
		log.Printf("Error getting uptime: %v", err)
		return models.Metric{}, err
	}

	metric := models.Metric{
		CPUUsage:  cpuPercent[0],
		RAMUsage:  vMem.UsedPercent,
		DiskUsage: dUsage.UsedPercent,
		Uptime:    uptime,
		CreatedAt: time.Now(),
	}

	return metric, nil
}

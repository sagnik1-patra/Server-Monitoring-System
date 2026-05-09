package services

import (
	"bufio"
	"os"
	"strings"
)

type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Message   string `json:"message"`
}

func GetRecentLogs(count int, filter string) ([]LogEntry, error) {
	// In a real system, we might read from /var/log/syslog or a specific app log.
	// For this demo, we'll return some mock data or read a sample file if it exists.
	
	logs := []LogEntry{
		{Timestamp: "2026-05-10 00:01:23", Level: "INFO", Message: "System startup initiated"},
		{Timestamp: "2026-05-10 00:02:45", Level: "INFO", Message: "Database connection established"},
		{Timestamp: "2026-05-10 00:03:12", Level: "WARNING", Message: "High memory pressure detected"},
		{Timestamp: "2026-05-10 00:04:55", Level: "ERROR", Message: "Docker container 'web_app' exited unexpectedly"},
	}

	if filter != "" {
		var filtered []LogEntry
		for _, log := range logs {
			if strings.EqualFold(log.Level, filter) {
				filtered = append(filtered)
			}
		}
		return filtered, nil
	}

	return logs, nil
}

// Function to tail a file - simplified for this project
func TailLogFile(path string, lines chan<- LogEntry) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		// Parse line and send to channel
		// This is just a placeholder logic
	}
}

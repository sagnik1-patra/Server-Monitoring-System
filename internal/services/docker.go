package services

import (
	"context"
	"log"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
)

type ContainerInfo struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Status string  `json:"status"`
	State  string  `json:"state"`
	CPU    float64 `json:"cpu"`
	RAM    float64 `json:"ram"`
}

func GetDockerContainers() ([]ContainerInfo, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	defer cli.Close()

	containers, err := cli.ContainerList(context.Background(), types.ContainerListOptions{All: true})
	if err != nil {
		return nil, err
	}

	var infos []ContainerInfo
	for _, container := range containers {
		name := "unknown"
		if len(container.Names) > 0 {
			name = container.Names[0]
		}

		infos = append(infos, ContainerInfo{
			ID:     container.ID[:12],
			Name:   name,
			Status: container.Status,
			State:  container.State,
			// For a production app, we'd fetch stats for each container.
			// Simplified here to avoid complex stream parsing for now.
			CPU: 0.0, 
			RAM: 0.0,
		})
	}

	return infos, nil
}

func CheckContainerStatusChanges(previous map[string]string) ([]string, map[string]string) {
	current := make(map[string]string)
	var alerts []string

	infos, err := GetDockerContainers()
	if err != nil {
		log.Printf("Docker error: %v", err)
		return nil, previous
	}

	for _, info := range infos {
		current[info.ID] = info.State
		if prevState, ok := previous[info.ID]; ok {
			if prevState == "running" && info.State != "running" {
				alerts = append(alerts, "Container "+info.Name+" ("+info.ID+") stopped unexpectedly!")
			}
		}
	}

	return alerts, current
}

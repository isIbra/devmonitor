package main

import (
	"fmt"
	"os/exec"
	"strings"
)

// DockerContainer represents a running Docker container
type DockerContainer struct {
	ID     string
	Name   string
	Image  string
	Ports  string
	Status string
}

// Get running Docker containers
func getDockerContainers() []DockerContainer {
	var containers []DockerContainer

	// Check if Docker is running - use simpler format
	cmd := exec.Command("docker", "ps", "--format", "{{.ID}}|{{.Names}}|{{.Image}}|{{.Ports}}|{{.Status}}")
	output, err := cmd.Output()
	if err != nil {
		return containers // Return empty if Docker not available
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}

		parts := strings.Split(line, "|")
		if len(parts) >= 5 {
			container := DockerContainer{
				ID:     parts[0],
				Name:   parts[1],
				Image:  parts[2],
				Ports:  parts[3],
				Status: parts[4],
			}
			containers = append(containers, container)
		}
	}

	return containers
}

// Display Docker containers
func displayDockerContainers(containers []DockerContainer) {
	fmt.Println("\n=== Running Docker Containers ===")
	if len(containers) == 0 {
		fmt.Println("No Docker containers found")
		return
	}

	for _, c := range containers {
		fmt.Printf("Container: %s\n", c.Name)
		fmt.Printf("  Image: %s\n", c.Image)
		fmt.Printf("  Ports: %s\n", c.Ports)
		fmt.Printf("  Status: %s\n", c.Status)
		fmt.Println()
	}
}

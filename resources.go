package main

import (
    "fmt"
    "os/exec"
    "strconv"
    "strings"
)

// MonitorItem represents a unified process or container
type MonitorItem struct {
    Type        string  // "process" or "container"
    Name        string  // Process name or container name
    Port        string  // Port (empty for containers without exposed ports)
    PID         string  // Process ID (empty for containers)
    ContainerID string  // Container ID (empty for processes)
    Image       string  // Container image (empty for processes)
    CPUUsage    float64 // CPU usage percentage
    MemoryUsage string  // Memory usage (e.g., "250MB")
    Status      string  // Running status
}

// Get CPU usage for a specific PID
func getCPUUsage(pid string) float64 {
    if pid == "" {
        return 0.0
    }
    
    cmd := exec.Command("ps", "-p", pid, "-o", "%cpu=")
    output, err := cmd.Output()
    if err != nil {
        return 0.0
    }
    
    cpuStr := strings.TrimSpace(string(output))
    cpu, err := strconv.ParseFloat(cpuStr, 64)
    if err != nil {
        return 0.0
    }
    
    return cpu
}

// Get memory usage for a specific PID (in MB)
func getMemoryUsage(pid string) string {
    if pid == "" {
        return "0MB"
    }
    
    cmd := exec.Command("ps", "-p", pid, "-o", "rss=")
    output, err := cmd.Output()
    if err != nil {
        return "0MB"
    }
    
    memStr := strings.TrimSpace(string(output))
    memKB, err := strconv.Atoi(memStr)
    if err != nil {
        return "0MB"
    }
    
    memMB := memKB / 1024
    if memMB < 1 {
        return "< 1MB"
    }
    
    return fmt.Sprintf("%dMB", memMB)
}

// Get container resource usage
func getContainerResources(containerName string) (float64, string) {
    cmd := exec.Command("docker", "stats", "--no-stream", "--format", "{{.CPUPerc}},{{.MemUsage}}", containerName)
    output, err := cmd.Output()
    if err != nil {
        return 0.0, "0MB"
    }
    
    stats := strings.TrimSpace(string(output))
    parts := strings.Split(stats, ",")
    if len(parts) != 2 {
        return 0.0, "0MB"
    }
    
    // Parse CPU percentage (remove % sign)
    cpuStr := strings.TrimSuffix(parts[0], "%")
    cpu, err := strconv.ParseFloat(cpuStr, 64)
    if err != nil {
        cpu = 0.0
    }
    
    // Parse memory usage (take just the used part before "/")
    memParts := strings.Split(parts[1], " / ")
    memUsage := "0MB"
    if len(memParts) > 0 {
        memUsage = memParts[0]
    }
    
    return cpu, memUsage
}

// Get all monitor items (processes + containers unified)
func getAllMonitorItems() []MonitorItem {
    var items []MonitorItem
    usedPorts := make(map[string]bool)
    config := getConfig()
    
    // First, add containers (they take priority for port display) - if Docker monitoring is enabled
    if config.EnableDockerMonitoring {
        containers := getDockerContainers()
        for _, c := range containers {
            cpu, memory := getContainerResources(c.Name)
            
            // Extract port from container ports string if available
            port := ""
            if strings.Contains(c.Ports, "->") {
                // Parse "0.0.0.0:5432->5432/tcp" format
                if strings.Contains(c.Ports, ":") && strings.Contains(c.Ports, "->") {
                    portPart := strings.Split(c.Ports, ":")[1] // Get "5432->5432/tcp"
                    if strings.Contains(portPart, "->") {
                        port = strings.Split(portPart, "->")[0] // Get "5432"
                        usedPorts[port] = true // Mark this port as used by container
                    }
                }
            }
            
            item := MonitorItem{
                Type:        "container",
                Name:        c.Name,
                Port:        port,
                ContainerID: c.ID,
                Image:       c.Image,
                CPUUsage:    cpu,
                MemoryUsage: memory,
                Status:      c.Status,
            }
            items = append(items, item)
        }
    }
    
    // Then add processes, but skip Docker backend processes and ports already used by containers - if Process monitoring is enabled
    if config.EnableProcessMonitoring {
        processes := scanDevPorts()
        for _, p := range processes {
            // Skip Docker backend processes
            if isDockerBackendProcess(p.Name) {
                continue
            }
            
            // Skip if this port is already handled by a container
            if usedPorts[p.Port] {
                continue
            }
            
            cpu := getCPUUsage(p.PID)
            memory := getMemoryUsage(p.PID)
            
            item := MonitorItem{
                Type:        "process",
                Name:        p.Name,
                Port:        p.Port,
                PID:         p.PID,
                CPUUsage:    cpu,
                MemoryUsage: memory,
                Status:      "running",
            }
            items = append(items, item)
        }
    }
    
    return items
}

// Check if a process is a Docker backend process
func isDockerBackendProcess(processName string) bool {
    dockerProcesses := []string{
        "com.docker.backend",
        "com.docker.hyperkit",
        "com.docker.vpnkit",
        "docker-proxy",
        "dockerd",
        "containerd",
        "colima",
    }
    
    processLower := strings.ToLower(processName)
    for _, dockerProc := range dockerProcesses {
        if strings.Contains(processLower, dockerProc) {
            return true
        }
    }
    
    return false
}

// Get CPU usage indicator emoji
func getCPUIndicator(cpu float64) string {
    if cpu > 70 {
        return "🔴" // High
    } else if cpu > 30 {
        return "🟡" // Medium  
    }
    return "🟢" // Low
}
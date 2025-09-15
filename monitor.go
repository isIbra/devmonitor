package main

import (
	"fmt"
	"net"
	"os/exec"
	"strings"
	"time"
)

// DevProcess reperesent a running development process

type DevProcess struct {
	Name string
	PID  string
	Port string
}

// Get development ports from configuration
func getDevPorts() []string {
	ports := getAllMonitoredPorts()
	
	var portStrings []string
	for _, port := range ports {
		portStrings = append(portStrings, fmt.Sprintf("%d", port))
	}
	
	return portStrings
}

// check if the ports is running
func isPortOpen(port string) bool {
	conn, err := net.DialTimeout("tcp", "localhost:"+port, 1*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// Get process using a specfic port
func getProcessOnPort(port string) *DevProcess {
	cmd := exec.Command("lsof", "-ti:"+port)
	output, err := cmd.Output()
	if err != nil {
		return nil
	}

	pid := strings.TrimSpace(string(output))
	if pid == "" {
		return nil
	}

	// get process name
	cmd = exec.Command("ps", "-p", pid, "-o", "comm=")
	nameOutput, err := cmd.Output()
	if err != nil {
		return nil
	}

	name := strings.TrimSpace(string(nameOutput))

	return &DevProcess{
		Name: name,
		PID:  pid,
		Port: port,
	}
}

// Scan all development ports
func scanDevPorts() []DevProcess {
	var activeProcesses []DevProcess
	
	// Get ports from configuration
	devPorts := getDevPorts()

	for _, port := range devPorts {
		if isPortOpen(port) {
			if process := getProcessOnPort(port); process != nil {
				activeProcesses = append(activeProcesses, *process)
			}
		}
	}
	return activeProcesses
}

// display
func displayProcesses(processes []DevProcess) {
	fmt.Println("\n=== Active Dev Processes ===")
	if len(processes) == 0 {
		fmt.Println("No development processes found")
		return
	}

	for _, p := range processes {
		fmt.Printf("Port %s: %s (PID: %s)\n", p.Port, p.Name, p.PID)
	}
}

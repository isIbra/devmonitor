package main

import (
    "fmt"
    "os/exec"
    "strings"
    "time"
)

// ProcessCommand represents a command to restart a process
type ProcessCommand struct {
    PID         string
    ProcessName string
    Port        string
    Command     string
    WorkingDir  string
}

var processCommands = make(map[string]ProcessCommand)

// Detect and store the command used to start a process
func detectProcessCommand(pid, processName, port string) ProcessCommand {
    cmd := ProcessCommand{
        PID:         pid,
        ProcessName: processName,
        Port:        port,
    }

    // Try to get the full command line
    psCmd := exec.Command("ps", "-p", pid, "-o", "command=")
    output, err := psCmd.Output()
    if err == nil {
        fullCommand := strings.TrimSpace(string(output))
        cmd.Command = fullCommand
    }

    // Try to get working directory
    pwdCmd := exec.Command("lsof", "-p", pid, "-d", "cwd", "-F", "n")
    output, err = pwdCmd.Output()
    if err == nil {
        lines := strings.Split(string(output), "\n")
        for _, line := range lines {
            if strings.HasPrefix(line, "n") {
                cmd.WorkingDir = strings.TrimPrefix(line, "n")
                break
            }
        }
    }

    // Store the command for this port
    processCommands[port] = cmd
    return cmd
}

// Restart a process by killing it and starting it again
func restartProcess(pid, processName, port string) error {
    fmt.Printf("Restarting %s on port %s...\n", processName, port)
    
    // Get or detect the process command
    cmd, exists := processCommands[port]
    if !exists {
        cmd = detectProcessCommand(pid, processName, port)
    }
    
    // Kill the process first
    killErr := exec.Command("kill", pid).Run()
    if killErr != nil {
        // Try force kill
        exec.Command("kill", "-9", pid).Run()
    }
    
    // Wait a moment for the process to die
    time.Sleep(2 * time.Second)
    
    // Try to restart with detected command
    if cmd.Command != "" && !isSystemProcess(cmd.Command) {
        return restartWithCommand(cmd)
    }
    
    // Try common restart patterns
    return restartWithCommonPatterns(port, processName)
}

// Check if this is a system process we shouldn't restart
func isSystemProcess(command string) bool {
    systemKeywords := []string{
        "/System/",
        "/usr/bin/",
        "/usr/sbin/",
        "launchd",
        "kernel_task",
    }
    
    for _, keyword := range systemKeywords {
        if strings.Contains(command, keyword) {
            return true
        }
    }
    return false
}

// Restart with the detected command
func restartWithCommand(cmd ProcessCommand) error {
    var execCmd *exec.Cmd
    
    // Parse the command
    parts := strings.Fields(cmd.Command)
    if len(parts) == 0 {
        return fmt.Errorf("empty command")
    }
    
    // Create the command
    if len(parts) == 1 {
        execCmd = exec.Command(parts[0])
    } else {
        execCmd = exec.Command(parts[0], parts[1:]...)
    }
    
    // Set working directory if we have it
    if cmd.WorkingDir != "" {
        execCmd.Dir = cmd.WorkingDir
    }
    
    // Start the process in background
    return execCmd.Start()
}

// Try common restart patterns based on port and process name
func restartWithCommonPatterns(port, processName string) error {
    patterns := getRestartPatterns(port, processName)
    
    for _, pattern := range patterns {
        fmt.Printf("Trying: %s\n", pattern.Description)
        
        var cmd *exec.Cmd
        if len(pattern.Args) == 0 {
            cmd = exec.Command(pattern.Command)
        } else {
            cmd = exec.Command(pattern.Command, pattern.Args...)
        }
        
        if pattern.WorkingDir != "" {
            cmd.Dir = pattern.WorkingDir
        }
        
        err := cmd.Start()
        if err == nil {
            fmt.Printf("Successfully started with: %s\n", pattern.Description)
            return nil
        }
    }
    
    return fmt.Errorf("could not restart process")
}

// RestartPattern represents a way to restart a service
type RestartPattern struct {
    Command     string
    Args        []string
    WorkingDir  string
    Description string
}

// Get common restart patterns for different types of processes
func getRestartPatterns(port, processName string) []RestartPattern {
    var patterns []RestartPattern
    
    // Common web development patterns
    switch port {
    case "3000":
        patterns = append(patterns,
            RestartPattern{"npm", []string{"start"}, "", "npm start"},
            RestartPattern{"npm", []string{"run", "dev"}, "", "npm run dev"},
            RestartPattern{"yarn", []string{"start"}, "", "yarn start"},
            RestartPattern{"yarn", []string{"dev"}, "", "yarn dev"},
            RestartPattern{"next", []string{"dev"}, "", "next dev"},
        )
    case "8080":
        patterns = append(patterns,
            RestartPattern{"mvn", []string{"spring-boot:run"}, "", "Maven Spring Boot"},
            RestartPattern{"gradle", []string{"bootRun"}, "", "Gradle Boot Run"},
        )
    case "8000":
        patterns = append(patterns,
            RestartPattern{"python", []string{"manage.py", "runserver"}, "", "Django dev server"},
            RestartPattern{"python3", []string{"manage.py", "runserver"}, "", "Django dev server (python3)"},
        )
    case "4000":
        patterns = append(patterns,
            RestartPattern{"mix", []string{"phx.server"}, "", "Phoenix server"},
        )
    }
    
    // Process name based patterns
    if strings.Contains(strings.ToLower(processName), "next") {
        patterns = append(patterns,
            RestartPattern{"npm", []string{"run", "dev"}, "", "Next.js dev"},
            RestartPattern{"yarn", []string{"dev"}, "", "Next.js dev (yarn)"},
        )
    }
    
    return patterns
}

// Open localhost URL in default browser
func openLocalhost(port string) error {
    url := fmt.Sprintf("http://localhost:%s", port)
    fmt.Printf("Opening %s in browser...\n", url)
    
    // macOS command to open URL
    return exec.Command("open", url).Start()
}

// Restart Docker container
func restartContainer(containerName string) error {
    fmt.Printf("Restarting container %s...\n", containerName)
    return exec.Command("docker", "restart", containerName).Run()
}
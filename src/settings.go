package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Interactive settings management
func handleSettingsInput() {
	scanner := bufio.NewScanner(os.Stdin)
	
	for {
		fmt.Printf("\nEnter your choice (0-8): ")
		if !scanner.Scan() {
			break
		}
		
		input := strings.TrimSpace(scanner.Text())
		switch input {
		case "0":
			fmt.Println("Returning to menu...")
			return
		case "1":
			toggleProcessMonitoring()
		case "2":
			toggleDockerMonitoring()
		case "3":
			toggleAutoRestart()
		case "4":
			addCustomPortInteractive()
		case "5":
			removeCustomPortInteractive()
		case "6":
			setRefreshIntervalInteractive()
		case "7":
			resetConfigInteractive()
		case "8":
			exportConfigInteractive()
		default:
			fmt.Printf("Invalid choice: %s. Please enter 0-8.\n", input)
		}
	}
}

// Toggle process monitoring
func toggleProcessMonitoring() {
	config := getConfig()
	newValue := !config.EnableProcessMonitoring
	
	err := toggleFeature("process_monitoring", newValue)
	if err != nil {
		fmt.Printf("Error toggling process monitoring: %v\n", err)
		return
	}
	
	status := "DISABLED"
	if newValue {
		status = "ENABLED"
	}
	fmt.Printf("✅ Process Monitoring %s\n", status)
}

// Toggle docker monitoring
func toggleDockerMonitoring() {
	config := getConfig()
	newValue := !config.EnableDockerMonitoring
	
	err := toggleFeature("docker_monitoring", newValue)
	if err != nil {
		fmt.Printf("Error toggling docker monitoring: %v\n", err)
		return
	}
	
	status := "DISABLED"
	if newValue {
		status = "ENABLED"
	}
	fmt.Printf("✅ Docker Monitoring %s\n", status)
}

// Toggle auto-restart
func toggleAutoRestart() {
	config := getConfig()
	newValue := !config.EnableAutoRestart
	
	err := toggleFeature("auto_restart", newValue)
	if err != nil {
		fmt.Printf("Error toggling auto-restart: %v\n", err)
		return
	}
	
	status := "DISABLED"
	if newValue {
		status = "ENABLED"
	}
	fmt.Printf("✅ Auto-Restart %s\n", status)
	
	if newValue {
		fmt.Println("⚠️  WARNING: Auto-restart will automatically restart crashed processes!")
	}
}

// Add custom port interactively
func addCustomPortInteractive() {
	fmt.Printf("Enter port number to add (1-65535): ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}
	
	input := strings.TrimSpace(scanner.Text())
	port, err := strconv.Atoi(input)
	if err != nil {
		fmt.Printf("Invalid port number: %s\n", input)
		return
	}
	
	if port < 1 || port > 65535 {
		fmt.Printf("Port must be between 1 and 65535, got: %d\n", port)
		return
	}
	
	err = addCustomPort(port)
	if err != nil {
		fmt.Printf("Error adding port: %v\n", err)
		return
	}
	
	fmt.Printf("✅ Added port %d to custom ports\n", port)
}

// Remove custom port interactively
func removeCustomPortInteractive() {
	config := getConfig()
	if len(config.CustomPorts) == 0 {
		fmt.Println("No custom ports configured")
		return
	}
	
	fmt.Printf("Custom ports: %v\n", config.CustomPorts)
	fmt.Printf("Enter port number to remove: ")
	
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}
	
	input := strings.TrimSpace(scanner.Text())
	port, err := strconv.Atoi(input)
	if err != nil {
		fmt.Printf("Invalid port number: %s\n", input)
		return
	}
	
	err = removeCustomPort(port)
	if err != nil {
		fmt.Printf("Error removing port: %v\n", err)
		return
	}
	
	fmt.Printf("✅ Removed port %d from custom ports\n", port)
}

// Set refresh interval interactively
func setRefreshIntervalInteractive() {
	fmt.Printf("Current refresh interval: %d seconds\n", getConfig().RefreshInterval)
	fmt.Printf("Enter new refresh interval (1-60 seconds): ")
	
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}
	
	input := strings.TrimSpace(scanner.Text())
	interval, err := strconv.Atoi(input)
	if err != nil {
		fmt.Printf("Invalid interval: %s\n", input)
		return
	}
	
	err = setRefreshInterval(interval)
	if err != nil {
		fmt.Printf("Error setting refresh interval: %v\n", err)
		return
	}
	
	fmt.Printf("✅ Set refresh interval to %d seconds\n", interval)
	fmt.Println("🔄 Restart DevMonitor for changes to take effect")
}

// Reset config interactively
func resetConfigInteractive() {
	fmt.Printf("⚠️  WARNING: This will reset ALL settings to defaults. Continue? (y/N): ")
	
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}
	
	input := strings.ToLower(strings.TrimSpace(scanner.Text()))
	if input != "y" && input != "yes" {
		fmt.Println("Reset cancelled")
		return
	}
	
	err := resetConfig()
	if err != nil {
		fmt.Printf("Error resetting config: %v\n", err)
		return
	}
	
	fmt.Println("✅ Configuration reset to defaults")
	fmt.Println("🔄 Restart DevMonitor for changes to take effect")
}

// Export config interactively
func exportConfigInteractive() {
	config, err := exportConfig()
	if err != nil {
		fmt.Printf("Error exporting config: %v\n", err)
		return
	}
	
	fmt.Println("\n" + strings.Repeat("=", 50))
	fmt.Println("📄 CURRENT CONFIGURATION:")
	fmt.Println(strings.Repeat("=", 50))
	fmt.Println(config)
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("\n💾 Configuration saved to: %s\n", getConfigPath())
}

// List all ports being monitored
func listAllPorts() {
	config := getConfig()
	
	fmt.Println("\n📡 ALL MONITORED PORTS:")
	fmt.Println(strings.Repeat("-", 30))
	
	fmt.Printf("Default Ports: %v\n", config.MonitoredPorts)
	if len(config.CustomPorts) > 0 {
		fmt.Printf("Custom Ports:  %v\n", config.CustomPorts)
	} else {
		fmt.Printf("Custom Ports:  None\n")
	}
	
	allPorts := getAllMonitoredPorts()
	fmt.Printf("Total Ports:   %d ports\n", len(allPorts))
	fmt.Printf("All Combined:  %v\n", allPorts)
}

// Show feature status
func showFeatureStatus() {
	config := getConfig()
	
	fmt.Println("\n⚙️ FEATURE STATUS:")
	fmt.Println(strings.Repeat("-", 25))
	
	features := map[string]bool{
		"Process Monitoring": config.EnableProcessMonitoring,
		"Docker Monitoring":  config.EnableDockerMonitoring,
		"System Monitoring":  config.EnableSystemMonitoring,
		"Crash Detection":    config.EnableCrashDetection,
		"Auto Restart":       config.EnableAutoRestart,
		"Notifications":      config.ShowNotifications,
		"Tooltips":          config.ShowTooltips,
		"Auto-start":        config.AutoStartOnBoot,
	}
	
	for name, enabled := range features {
		status := "❌ DISABLED"
		if enabled {
			status = "✅ ENABLED"
		}
		fmt.Printf("%-18s %s\n", name+":", status)
	}
}

// Quick settings helper commands
func quickToggleProcess() {
	toggleProcessMonitoring()
}

func quickToggleDocker() {
	toggleDockerMonitoring()
}

func quickToggleSystem() {
	config := getConfig()
	newValue := !config.EnableSystemMonitoring
	
	err := toggleFeature("system_monitoring", newValue)
	if err != nil {
		fmt.Printf("Error toggling system monitoring: %v\n", err)
		return
	}
	
	status := "DISABLED"
	if newValue {
		status = "ENABLED"
	}
	fmt.Printf("✅ System Monitoring %s\n", status)
}
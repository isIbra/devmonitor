package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Show native macOS input dialog using AppleScript
func showInputDialog(title, message, defaultValue string) (string, error) {
	script := fmt.Sprintf(`
		display dialog "%s" ¬
		default answer "%s" ¬
		with title "%s" ¬
		with icon note ¬
		buttons {"Cancel", "OK"} ¬
		default button "OK"
		
		set userInput to text returned of result
		return userInput
	`, message, defaultValue, title)
	
	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.Output()
	if err != nil {
		return "", err // User cancelled or error
	}
	
	return strings.TrimSpace(string(output)), nil
}

// Show native macOS info dialog
func showInfoDialog(title, message string) {
	script := fmt.Sprintf(`
		display dialog "%s" ¬
		with title "%s" ¬
		with icon note ¬
		buttons {"OK"} ¬
		default button "OK"
	`, message, title)
	
	exec.Command("osascript", "-e", script).Run()
}

// Show native macOS error dialog
func showErrorDialog(title, message string) {
	script := fmt.Sprintf(`
		display dialog "%s" ¬
		with title "%s" ¬
		with icon stop ¬
		buttons {"OK"} ¬
		default button "OK"
	`, message, title)
	
	exec.Command("osascript", "-e", script).Run()
}

// Show native macOS confirmation dialog
func showConfirmDialog(title, message string) (bool, error) {
	script := fmt.Sprintf(`
		display dialog "%s" ¬
		with title "%s" ¬
		with icon caution ¬
		buttons {"Cancel", "Yes"} ¬
		default button "Cancel"
	`, message, title)
	
	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.Output()
	if err != nil {
		return false, err // User cancelled
	}
	
	return strings.Contains(string(output), "Yes"), nil
}

// Show notification (bonus feature)
func showNotification(title, message string) {
	script := fmt.Sprintf(`
		display notification "%s" ¬
		with title "%s" ¬
		sound name "Glass"
	`, message, title)
	
	exec.Command("osascript", "-e", script).Run()
}

// Validation functions
func validatePort(portStr string) (int, error) {
	if portStr == "" {
		return 0, fmt.Errorf("port cannot be empty")
	}
	
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return 0, fmt.Errorf("invalid port number: %s", portStr)
	}
	
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("port must be between 1 and 65535, got %d", port)
	}
	
	return port, nil
}

func validateInterval(intervalStr string) (int, error) {
	if intervalStr == "" {
		return 0, fmt.Errorf("interval cannot be empty")
	}
	
	interval, err := strconv.Atoi(intervalStr)
	if err != nil {
		return 0, fmt.Errorf("invalid interval: %s", intervalStr)
	}
	
	if interval < 1 || interval > 60 {
		return 0, fmt.Errorf("interval must be between 1 and 60 seconds, got %d", interval)
	}
	
	return interval, nil
}

// Enhanced port management with better UX
func showQuickAddPortDialog() {
	go func() {
		// Show common ports as a selection dialog
		script := `
			set commonPorts to {"3001", "3002", "8081", "8082", "4200", "4300", "5000", "5173", "8888", "9000", "Custom..."}
			
			set selectedPort to choose from list commonPorts ¬
			with title "Add Common Port" ¬
			with prompt "Select a common development port to add:" ¬
			default items {"3001"} ¬
			without multiple selections allowed
			
			if selectedPort is not false then
				return item 1 of selectedPort as string
			else
				error "User cancelled"
			end if
		`
		
		cmd := exec.Command("osascript", "-e", script)
		output, err := cmd.Output()
		if err != nil {
			return // User cancelled
		}
		
		selectedPort := strings.TrimSpace(string(output))
		
		if selectedPort == "Custom..." {
			// Fall back to input dialog for custom port
			showAddPortDialog()
			return
		}
		
		portNum, err := validatePort(selectedPort)
		if err != nil {
			showErrorDialog("Port Error", fmt.Sprintf("Error: %v", err))
			return
		}
		
		err = addCustomPort(portNum)
		if err != nil {
			showErrorDialog("Port Error", fmt.Sprintf("Could not add port: %v", err))
			return
		}
		
		showNotification("DevMonitor", fmt.Sprintf("Added port %d to monitoring", portNum))
		updateSettingsDisplay()
	}()
}

// Show port removal with list selection
func showQuickRemovePortDialog() {
	go func() {
		config := getConfig()
		if len(config.CustomPorts) == 0 {
			showInfoDialog("No Custom Ports", "No custom ports are configured to remove.")
			return
		}
		
		// Convert ports to strings for AppleScript
		var portStrings []string
		for _, port := range config.CustomPorts {
			portStrings = append(portStrings, fmt.Sprintf("\"%d\"", port))
		}
		
		portsListStr := strings.Join(portStrings, ", ")
		
		script := fmt.Sprintf(`
			set customPorts to {%s}
			
			set selectedPort to choose from list customPorts ¬
			with title "Remove Custom Port" ¬
			with prompt "Select a custom port to remove:" ¬
			without multiple selections allowed
			
			if selectedPort is not false then
				return item 1 of selectedPort as string
			else
				error "User cancelled"
			end if
		`, portsListStr)
		
		cmd := exec.Command("osascript", "-e", script)
		output, err := cmd.Output()
		if err != nil {
			return // User cancelled
		}
		
		selectedPort := strings.TrimSpace(string(output))
		selectedPort = strings.Trim(selectedPort, "\"") // Remove quotes
		
		portNum, err := validatePort(selectedPort)
		if err != nil {
			showErrorDialog("Port Error", fmt.Sprintf("Error: %v", err))
			return
		}
		
		err = removeCustomPort(portNum)
		if err != nil {
			showErrorDialog("Port Error", fmt.Sprintf("Could not remove port: %v", err))
			return
		}
		
		showNotification("DevMonitor", fmt.Sprintf("Removed port %d from monitoring", portNum))
		updateSettingsDisplay()
	}()
}
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Config represents the application configuration
type Config struct {
	// Port Management
	MonitoredPorts      []int  `json:"monitored_ports"`
	CustomPorts         []int  `json:"custom_ports"`
	
	// Feature Toggles
	EnableProcessMonitoring bool `json:"enable_process_monitoring"`
	EnableDockerMonitoring  bool `json:"enable_docker_monitoring"`
	EnableSystemMonitoring  bool `json:"enable_system_monitoring"`
	EnableCrashDetection    bool `json:"enable_crash_detection"`
	EnableAutoRestart       bool `json:"enable_auto_restart"`
	
	// Update Settings
	RefreshInterval int `json:"refresh_interval"` // in seconds
	
	// Notification Settings
	ShowNotifications   bool `json:"show_notifications"`
	NotifyCrashes       bool `json:"notify_crashes"`
	NotifyRestarts      bool `json:"notify_restarts"`
	
	// Auto-start
	AutoStartOnBoot bool `json:"auto_start_on_boot"`
	
	// UI Settings
	ShowTooltips        bool `json:"show_tooltips"`
	CompactTooltips     bool `json:"compact_tooltips"`
	ShowResourceBars    bool `json:"show_resource_bars"`
	
	// Advanced Settings
	CrashLogRetention   int `json:"crash_log_retention"` // days
	MaxCrashHistory     int `json:"max_crash_history"`   // per process
}

// Default configuration
var defaultConfig = Config{
	MonitoredPorts: []int{3000, 8080, 8000, 5432, 3306, 6379, 27017, 9200, 5173, 4000},
	CustomPorts:    []int{},
	
	EnableProcessMonitoring: true,
	EnableDockerMonitoring:  true,
	EnableSystemMonitoring:  true,
	EnableCrashDetection:    true,
	EnableAutoRestart:       false, // Off by default for safety
	
	RefreshInterval: 1, // 1 second
	
	ShowNotifications: true,
	NotifyCrashes:     true,
	NotifyRestarts:    true,
	
	AutoStartOnBoot: false,
	
	ShowTooltips:     true,
	CompactTooltips:  true,
	ShowResourceBars: true,
	
	CrashLogRetention: 30, // 30 days
	MaxCrashHistory:   10, // 10 crashes per process
}

var currentConfig Config
var configPath string

// Initialize configuration system
func initConfig() error {
	// Create ~/.devmonitor directory if it doesn't exist
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	
	devmonitorDir := filepath.Join(homeDir, ".devmonitor")
	err = os.MkdirAll(devmonitorDir, 0755)
	if err != nil {
		return err
	}
	
	configPath = filepath.Join(devmonitorDir, "config.json")
	
	// Load existing config or create default
	return loadConfig()
}

// Load configuration from file
func loadConfig() error {
	// Try to read existing config file
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// File doesn't exist, use default config
			fmt.Println("  📝 Creating default configuration...")
			currentConfig = defaultConfig
			if err := saveConfig(); err != nil {
				return fmt.Errorf("failed to save default config: %w", err)
			}
			return nil
		}
		return fmt.Errorf("failed to read config file: %w", err)
	}
	
	// Parse existing config
	err = json.Unmarshal(data, &currentConfig)
	if err != nil {
		fmt.Printf("  ⚠️ Warning: Config file corrupted, using defaults: %v\n", err)
		// If parsing fails, backup the corrupted file and use defaults
		if backupErr := backupCorruptedConfig(data); backupErr != nil {
			fmt.Printf("  ⚠️ Could not backup corrupted config: %v\n", backupErr)
		}
		currentConfig = defaultConfig
		return saveConfig()
	}
	
	// Merge with defaults for any missing fields
	mergeWithDefaults()
	
	fmt.Printf("  ✅ Configuration loaded (%d monitored ports, %d custom ports)\n", 
		len(currentConfig.MonitoredPorts), len(currentConfig.CustomPorts))
	return nil
}

// Backup corrupted configuration file
func backupCorruptedConfig(data []byte) error {
	backupPath := configPath + ".backup." + fmt.Sprintf("%d", time.Now().Unix())
	return os.WriteFile(backupPath, data, 0644)
}

// Save configuration to file
func saveConfig() error {
	data, err := json.MarshalIndent(currentConfig, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(configPath, data, 0644)
}

// Merge current config with defaults for missing fields
func mergeWithDefaults() {
	// Ensure monitored ports aren't empty
	if len(currentConfig.MonitoredPorts) == 0 {
		currentConfig.MonitoredPorts = defaultConfig.MonitoredPorts
	}
	
	// Ensure refresh interval is reasonable
	if currentConfig.RefreshInterval <= 0 {
		currentConfig.RefreshInterval = defaultConfig.RefreshInterval
	}
	
	// Ensure crash log retention is reasonable
	if currentConfig.CrashLogRetention <= 0 {
		currentConfig.CrashLogRetention = defaultConfig.CrashLogRetention
	}
	
	if currentConfig.MaxCrashHistory <= 0 {
		currentConfig.MaxCrashHistory = defaultConfig.MaxCrashHistory
	}
}

// Get current configuration
func getConfig() *Config {
	return &currentConfig
}

// Update configuration field and save
func updateConfig(updater func(*Config)) error {
	updater(&currentConfig)
	return saveConfig()
}

// Reset to default configuration
func resetConfig() error {
	currentConfig = defaultConfig
	return saveConfig()
}

// Add custom port
func addCustomPort(port int) error {
	config := getConfig()
	
	// Check if port already exists
	for _, p := range config.CustomPorts {
		if p == port {
			return fmt.Errorf("port %d already in custom ports", port)
		}
	}
	
	// Check if port exists in monitored ports
	for _, p := range config.MonitoredPorts {
		if p == port {
			return fmt.Errorf("port %d already in monitored ports", port)
		}
	}
	
	return updateConfig(func(c *Config) {
		c.CustomPorts = append(c.CustomPorts, port)
	})
}

// Remove custom port
func removeCustomPort(port int) error {
	return updateConfig(func(c *Config) {
		for i, p := range c.CustomPorts {
			if p == port {
				c.CustomPorts = append(c.CustomPorts[:i], c.CustomPorts[i+1:]...)
				break
			}
		}
	})
}

// Get all ports to monitor (monitored + custom)
func getAllMonitoredPorts() []int {
	config := getConfig()
	allPorts := make([]int, 0, len(config.MonitoredPorts)+len(config.CustomPorts))
	allPorts = append(allPorts, config.MonitoredPorts...)
	allPorts = append(allPorts, config.CustomPorts...)
	return allPorts
}

// Toggle feature
func toggleFeature(feature string, enabled bool) error {
	return updateConfig(func(c *Config) {
		switch feature {
		case "process_monitoring":
			c.EnableProcessMonitoring = enabled
		case "docker_monitoring":
			c.EnableDockerMonitoring = enabled
		case "system_monitoring":
			c.EnableSystemMonitoring = enabled
		case "crash_detection":
			c.EnableCrashDetection = enabled
		case "auto_restart":
			c.EnableAutoRestart = enabled
		case "notifications":
			c.ShowNotifications = enabled
		case "tooltips":
			c.ShowTooltips = enabled
		case "compact_tooltips":
			c.CompactTooltips = enabled
		case "resource_bars":
			c.ShowResourceBars = enabled
		case "auto_start":
			c.AutoStartOnBoot = enabled
		}
	})
}

// Set refresh interval
func setRefreshInterval(seconds int) error {
	if seconds < 1 || seconds > 60 {
		return fmt.Errorf("refresh interval must be between 1 and 60 seconds")
	}
	
	return updateConfig(func(c *Config) {
		c.RefreshInterval = seconds
	})
}

// Export configuration as JSON string (for debugging)
func exportConfig() (string, error) {
	data, err := json.MarshalIndent(currentConfig, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Import configuration from JSON string
func importConfig(jsonStr string) error {
	var newConfig Config
	err := json.Unmarshal([]byte(jsonStr), &newConfig)
	if err != nil {
		return err
	}
	
	currentConfig = newConfig
	mergeWithDefaults()
	return saveConfig()
}

// Get config file path for display
func getConfigPath() string {
	return configPath
}
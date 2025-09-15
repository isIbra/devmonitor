package main

import (
    "fmt"
    "flag"
    "os"
    "os/exec"
    "os/signal"
    "syscall"
)

// Build info (set by build script)
var (
    Version   = "dev"
    BuildTime = "unknown"
    GitCommit = "unknown"
)

func main() {
    // Handle version flag
    var showVersion = flag.Bool("version", false, "Show version information")
    var showHelp = flag.Bool("help", false, "Show help information")
    flag.Parse()
    
    if *showVersion {
        fmt.Printf("DevMonitor v%s\n", Version)
        fmt.Printf("Build: %s (%s)\n", BuildTime, GitCommit)
        return
    }
    
    if *showHelp {
        showHelpInfo()
        return
    }
    
    fmt.Printf("DevMonitor v%s starting...\n", Version)

    // Setup graceful shutdown
    setupGracefulShutdown()
    
    // Initialize systems with better error handling
    if err := initializeSystems(); err != nil {
        fmt.Printf("❌ Failed to initialize DevMonitor: %v\n", err)
        os.Exit(1)
    }

    // Start the tray application
    startRealTray()
}

// Show help information
func showHelpInfo() {
    fmt.Printf(`DevMonitor v%s - Professional Development Process Monitor

USAGE:
    devmonitor [OPTIONS]

OPTIONS:
    -version    Show version information
    -help       Show this help message

DESCRIPTION:
    DevMonitor is a macOS menu bar application that monitors your development
    processes, Docker containers, and system resources with beautiful native
    dialogs and real-time updates.

FEATURES:
    • Real-time process and container monitoring
    • Crash detection with auto-restart capabilities  
    • System resource monitoring (CPU, RAM, Disk)
    • Native macOS tray integration with hover tooltips
    • Configurable port monitoring with custom ports
    • Professional settings menu with native dialogs
    • Persistent configuration and crash logging

CONFIGURATION:
    Config file: ~/.devmonitor/config.json
    Crash logs:  ~/.devmonitor/crashes.json

USAGE:
    1. Run 'devmonitor' to start the menu bar application
    2. Click the tray icon to access monitoring and settings
    3. Use Settings menu to configure ports and toggles
    4. Hover over processes for detailed information

For more information: https://github.com/user/devmonitor
`, Version)
}

// Setup graceful shutdown handling
func setupGracefulShutdown() {
    c := make(chan os.Signal, 1)
    signal.Notify(c, os.Interrupt, syscall.SIGTERM)
    
    go func() {
        <-c
        fmt.Println("\n🛑 DevMonitor shutting down gracefully...")
        
        // Save any pending data
        if err := saveConfig(); err != nil {
            fmt.Printf("Warning: Could not save config: %v\n", err)
        }
        
        fmt.Println("✅ DevMonitor stopped")
        os.Exit(0)
    }()
}

// Initialize all systems with comprehensive error handling
func initializeSystems() error {
    fmt.Println("🔧 Initializing systems...")
    
    // Initialize configuration system
    fmt.Println("  📋 Loading configuration...")
    if err := initConfig(); err != nil {
        return fmt.Errorf("configuration system failed: %w", err)
    }
    
    // Initialize crash detection
    fmt.Println("  🚨 Setting up crash detection...")
    if err := initCrashDetection(); err != nil {
        // Crash detection is not critical, just warn
        fmt.Printf("  ⚠️ Warning: Crash detection unavailable: %v\n", err)
    }
    
    // Verify system commands are available
    fmt.Println("  🔍 Verifying system dependencies...")
    if err := verifySystemDependencies(); err != nil {
        return fmt.Errorf("system dependencies check failed: %w", err)
    }
    
    fmt.Println("✅ All systems initialized successfully")
    return nil
}

// Verify required system commands are available
func verifySystemDependencies() error {
    requiredCommands := []string{"lsof", "ps", "top", "osascript"}
    
    for _, cmd := range requiredCommands {
        if _, err := exec.LookPath(cmd); err != nil {
            return fmt.Errorf("required command '%s' not found: %w", cmd, err)
        }
    }
    
    return nil
}

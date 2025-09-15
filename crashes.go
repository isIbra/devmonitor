package main

import (
    "encoding/json"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "time"
)

// CrashRecord represents a single crash event
type CrashRecord struct {
    Timestamp   time.Time `json:"timestamp"`
    ProcessName string    `json:"process_name"`
    Port        string    `json:"port"`
    PID         string    `json:"pid"`
    Reason      string    `json:"reason"`
    Type        string    `json:"type"` // "process" or "container"
    CPUUsage    float64   `json:"cpu_usage"`
    MemoryUsage string    `json:"memory_usage"`
    Uptime      string    `json:"uptime"`
    ExitCode    string    `json:"exit_code"`
    Command     string    `json:"command"`
}

// CrashStats represents crash statistics for a port/process
type CrashStats struct {
    Port         string        `json:"port"`
    ProcessName  string        `json:"process_name"`
    TotalCrashes int           `json:"total_crashes"`
    LastCrash    time.Time     `json:"last_crash"`
    CrashHistory []CrashRecord `json:"crash_history"`
    AutoRestart  bool          `json:"auto_restart"`
}

var crashDatabase = make(map[string]*CrashStats) // Key: port
var knownProcesses = make(map[string]MonitorItem) // Track known processes
var crashLogPath = ""

// Initialize crash detection system
func initCrashDetection() error {
    // Create ~/.devmonitor directory
    homeDir, err := os.UserHomeDir()
    if err != nil {
        return err
    }
    
    devmonitorDir := filepath.Join(homeDir, ".devmonitor")
    err = os.MkdirAll(devmonitorDir, 0755)
    if err != nil {
        return err
    }
    
    crashLogPath = filepath.Join(devmonitorDir, "crashes.json")
    
    // Load existing crash data
    return loadCrashData()
}

// Load crash data from file
func loadCrashData() error {
    if crashLogPath == "" {
        return fmt.Errorf("crash log path not set")
    }
    
    data, err := os.ReadFile(crashLogPath)
    if err != nil {
        if os.IsNotExist(err) {
            // File doesn't exist yet, that's ok
            return nil
        }
        return err
    }
    
    var savedStats map[string]*CrashStats
    err = json.Unmarshal(data, &savedStats)
    if err != nil {
        return err
    }
    
    crashDatabase = savedStats
    return nil
}

// Save crash data to file
func saveCrashData() error {
    if crashLogPath == "" {
        return fmt.Errorf("crash log path not set")
    }
    
    data, err := json.MarshalIndent(crashDatabase, "", "  ")
    if err != nil {
        return err
    }
    
    return os.WriteFile(crashLogPath, data, 0644)
}

// Update known processes and detect crashes
func updateCrashDetection(currentItems []MonitorItem) {
    newProcesses := make(map[string]MonitorItem)
    
    // Build map of current processes
    for _, item := range currentItems {
        key := fmt.Sprintf("%s:%s", item.Type, item.Port)
        newProcesses[key] = item
    }
    
    // Check for disappeared processes (potential crashes)
    for key, oldItem := range knownProcesses {
        if _, exists := newProcesses[key]; !exists {
            // Process disappeared - record as crash
            recordCrash(oldItem, "disappeared")
        }
    }
    
    // Update known processes
    knownProcesses = newProcesses
}

// Record a crash event
func recordCrash(item MonitorItem, reason string) {
    port := item.Port
    if port == "" {
        port = item.Name // Use name as fallback for containers without ports
    }
    
    // Get or create crash stats
    stats, exists := crashDatabase[port]
    if !exists {
        stats = &CrashStats{
            Port:         port,
            ProcessName:  item.Name,
            TotalCrashes: 0,
            CrashHistory: make([]CrashRecord, 0),
            AutoRestart:  false,
        }
        crashDatabase[port] = stats
    }
    
    // Get additional crash details
    exitCode := getExitCode(item.PID)
    command := getProcessCommand(item.PID)
    uptime := getProcessUptime(item.PID)
    
    // Create crash record with enhanced details
    crash := CrashRecord{
        Timestamp:   time.Now(),
        ProcessName: item.Name,
        Port:        port,
        PID:         item.PID,
        Reason:      reason,
        Type:        item.Type,
        CPUUsage:    item.CPUUsage,
        MemoryUsage: item.MemoryUsage,
        Uptime:      uptime,
        ExitCode:    exitCode,
        Command:     command,
    }
    
    // Update stats
    stats.TotalCrashes++
    stats.LastCrash = crash.Timestamp
    stats.CrashHistory = append(stats.CrashHistory, crash)
    
    // Keep only last 10 crash records
    if len(stats.CrashHistory) > 10 {
        stats.CrashHistory = stats.CrashHistory[len(stats.CrashHistory)-10:]
    }
    
    fmt.Printf("🚨 Crash detected: %s on port %s (Total: %d)\n", 
        item.Name, port, stats.TotalCrashes)
    
    // Save to file
    saveCrashData()
    
    // Auto-restart if enabled
    if stats.AutoRestart {
        go func() {
            time.Sleep(2 * time.Second) // Wait before restarting
            fmt.Printf("🔄 Auto-restarting %s...\n", item.Name)
            if item.Type == "process" {
                restartProcess(item.PID, item.Name, item.Port)
            } else if item.Type == "container" {
                restartContainer(item.Name)
            }
        }()
    }
}

// Get crash stats for a port
func getCrashStats(port string) *CrashStats {
    return crashDatabase[port]
}

// Get crash indicator emoji based on crash count
func getCrashIndicator(crashCount int, lastCrash time.Time) string {
    if crashCount == 0 {
        return "" // No indicator for stable processes
    }
    
    // Check if last crash was recent (within 1 hour)
    isRecent := time.Since(lastCrash) < time.Hour
    
    if crashCount >= 5 {
        if isRecent {
            return "💀" // Frequent crashes, recent
        }
        return "⚠️"  // Frequent crashes, old
    } else if crashCount >= 2 {
        if isRecent {
            return "🚨" // Some crashes, recent
        }
        return "⚡" // Some crashes, old
    }
    
    if isRecent {
        return "🔸" // Single recent crash
    }
    return "📉" // Single old crash
}

// Get crash summary for tooltip
func getCrashSummary(port string) string {
    stats := getCrashStats(port)
    if stats == nil || stats.TotalCrashes == 0 {
        return "No crashes recorded"
    }
    
    lastCrashAgo := time.Since(stats.LastCrash)
    var timeAgo string
    
    if lastCrashAgo < time.Minute {
        timeAgo = "just now"
    } else if lastCrashAgo < time.Hour {
        timeAgo = fmt.Sprintf("%dm ago", int(lastCrashAgo.Minutes()))
    } else if lastCrashAgo < 24*time.Hour {
        timeAgo = fmt.Sprintf("%dh ago", int(lastCrashAgo.Hours()))
    } else {
        timeAgo = fmt.Sprintf("%dd ago", int(lastCrashAgo.Hours()/24))
    }
    
    return fmt.Sprintf("Crashes: %d (last: %s)", stats.TotalCrashes, timeAgo)
}

// Enable/disable auto-restart for a port
func setAutoRestart(port string, enabled bool) {
    stats := getCrashStats(port)
    if stats == nil {
        stats = &CrashStats{
            Port:         port,
            TotalCrashes: 0,
            AutoRestart:  enabled,
        }
        crashDatabase[port] = stats
    } else {
        stats.AutoRestart = enabled
    }
    
    saveCrashData()
    
    status := "disabled"
    if enabled {
        status = "enabled"
    }
    fmt.Printf("Auto-restart %s for port %s\n", status, port)
}

// Clear crash history for a port
func clearCrashHistory(port string) {
    if stats, exists := crashDatabase[port]; exists {
        stats.TotalCrashes = 0
        stats.CrashHistory = make([]CrashRecord, 0)
        stats.LastCrash = time.Time{}
        saveCrashData()
        fmt.Printf("Cleared crash history for port %s\n", port)
    }
}

// Helper functions to get crash details
func getExitCode(pid string) string {
    if pid == "" {
        return "unknown"
    }
    // Try to get exit code (this is tricky on Unix systems after process is gone)
    return "terminated"
}

func getProcessCommand(pid string) string {
    if pid == "" {
        return ""
    }
    
    cmd := exec.Command("ps", "-p", pid, "-o", "command=")
    output, err := cmd.Output()
    if err != nil {
        return ""
    }
    
    return strings.TrimSpace(string(output))
}

func getProcessUptime(pid string) string {
    if pid == "" {
        return "unknown"
    }
    
    // Get process start time
    cmd := exec.Command("ps", "-p", pid, "-o", "lstart=")
    output, err := cmd.Output()
    if err != nil {
        return "unknown"
    }
    
    startTimeStr := strings.TrimSpace(string(output))
    startTime, err := time.Parse("Mon Jan _2 15:04:05 2006", startTimeStr)
    if err != nil {
        return "unknown"
    }
    
    uptime := time.Since(startTime)
    
    if uptime < time.Minute {
        return fmt.Sprintf("%ds", int(uptime.Seconds()))
    } else if uptime < time.Hour {
        return fmt.Sprintf("%dm", int(uptime.Minutes()))
    } else if uptime < 24*time.Hour {
        return fmt.Sprintf("%dh", int(uptime.Hours()))
    }
    
    return fmt.Sprintf("%dd", int(uptime.Hours()/24))
}

// Display crash logs for a specific port
func showCrashLogs(port string) {
    stats := getCrashStats(port)
    if stats == nil || len(stats.CrashHistory) == 0 {
        fmt.Printf("\n📊 No crash logs found for port %s\n", port)
        return
    }
    
    fmt.Printf("\n" + strings.Repeat("=", 60) + "\n")
    fmt.Printf("🚨 CRASH LOGS FOR PORT %s (%s)\n", port, stats.ProcessName)
    fmt.Printf(strings.Repeat("=", 60) + "\n")
    fmt.Printf("Total crashes: %d\n", stats.TotalCrashes)
    if stats.AutoRestart {
        fmt.Printf("Auto-restart: ✅ ENABLED\n")
    } else {
        fmt.Printf("Auto-restart: ❌ DISABLED\n")
    }
    fmt.Printf("\n📋 CRASH HISTORY (most recent first):\n\n")
    
    // Display crashes in reverse order (most recent first)
    for i := len(stats.CrashHistory) - 1; i >= 0; i-- {
        crash := stats.CrashHistory[i]
        crashNum := len(stats.CrashHistory) - i
        
        fmt.Printf("━━━ CRASH #%d ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n", crashNum)
        fmt.Printf("⏰ Time:     %s\n", crash.Timestamp.Format("2006-01-02 15:04:05"))
        fmt.Printf("📱 Process:  %s (PID: %s)\n", crash.ProcessName, crash.PID)
        fmt.Printf("🔧 Type:     %s\n", crash.Type)
        fmt.Printf("💾 Port:     %s\n", crash.Port)
        fmt.Printf("❗ Reason:   %s\n", crash.Reason)
        if crash.ExitCode != "" {
            fmt.Printf("📤 Exit:     %s\n", crash.ExitCode)
        }
        if crash.CPUUsage > 0 {
            fmt.Printf("💻 CPU:      %.1f%%\n", crash.CPUUsage)
        }
        if crash.MemoryUsage != "" {
            fmt.Printf("🧠 Memory:   %s\n", crash.MemoryUsage)
        }
        if crash.Uptime != "" {
            fmt.Printf("⏱️ Uptime:   %s\n", crash.Uptime)
        }
        if crash.Command != "" {
            fmt.Printf("⚙️ Command:  %s\n", crash.Command)
        }
        
        // Time since crash
        timeSince := time.Since(crash.Timestamp)
        var timeSinceStr string
        if timeSince < time.Minute {
            timeSinceStr = "just now"
        } else if timeSince < time.Hour {
            timeSinceStr = fmt.Sprintf("%d minutes ago", int(timeSince.Minutes()))
        } else if timeSince < 24*time.Hour {
            timeSinceStr = fmt.Sprintf("%d hours ago", int(timeSince.Hours()))
        } else {
            timeSinceStr = fmt.Sprintf("%d days ago", int(timeSince.Hours()/24))
        }
        fmt.Printf("🕐 Ago:      %s\n", timeSinceStr)
        fmt.Printf("\n")
    }
    
    fmt.Printf(strings.Repeat("=", 60) + "\n")
    fmt.Printf("💡 TIP: Use 'Clear Crashes' to reset the counter\n")
    fmt.Printf("🤖 TIP: Enable 'Auto-Restart' to restart crashed processes automatically\n")
    fmt.Printf(strings.Repeat("=", 60) + "\n\n")
}

// Show all crash logs (summary view)
func showAllCrashLogs() {
    if len(crashDatabase) == 0 {
        fmt.Printf("\n📊 No crash data found\n\n")
        return
    }
    
    fmt.Printf("\n" + strings.Repeat("=", 50) + "\n")
    fmt.Printf("🚨 ALL CRASH LOGS SUMMARY\n")
    fmt.Printf(strings.Repeat("=", 50) + "\n")
    
    totalCrashes := 0
    for port, stats := range crashDatabase {
        if stats.TotalCrashes > 0 {
            indicator := getCrashIndicator(stats.TotalCrashes, stats.LastCrash)
            autoRestart := "❌"
            if stats.AutoRestart {
                autoRestart = "✅"
            }
            
            timeSince := ""
            if !stats.LastCrash.IsZero() {
                timeSince = time.Since(stats.LastCrash).Round(time.Minute).String()
            }
            
            fmt.Printf("%s Port %s: %s\n", indicator, port, stats.ProcessName)
            fmt.Printf("   Crashes: %d | Last: %s ago | Auto-restart: %s\n", 
                stats.TotalCrashes, timeSince, autoRestart)
            fmt.Printf("\n")
            
            totalCrashes += stats.TotalCrashes
        }
    }
    
    fmt.Printf("Total crashes across all processes: %d\n", totalCrashes)
    fmt.Printf(strings.Repeat("=", 50) + "\n\n")
}
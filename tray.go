package main

import (
    "fmt"
    "os/exec"
    "time"
    "github.com/getlantern/systray"
)

var monitorMenuItems []*systray.MenuItem
var actionMenuItems [][]*systray.MenuItem // Multiple action buttons per item
var detailMenuItems [][]*systray.MenuItem // Per-process detail items
var systemResourcesItem *systray.MenuItem
var systemDetailsItems []*systray.MenuItem
var settingsMenuItem *systray.MenuItem
var settingsItems []*systray.MenuItem
var currentItems []MonitorItem
var systemExpanded = false
var settingsExpanded = false
var processExpanded = make(map[int]bool) // Track which processes are expanded

  func startRealTray() {
      systray.Run(onReady, onExit)
  }

  func onReady() {
    systray.SetTitle("⚪")
    systray.SetTooltip("DevMonitor")

    // Create system resources section (expandable)
    systemResourcesItem = systray.AddMenuItem("▶ 💻 System Resources", "Click to expand system info")
    
    // Create system detail items (hidden by default)
    cpuItem := systray.AddMenuItem("    CPU: Loading...", "")
    ramItem := systray.AddMenuItem("    RAM: Loading...", "")
    diskItem := systray.AddMenuItem("    Disk: Loading...", "")
    loadItem := systray.AddMenuItem("    Load: Loading...", "")
    uptimeItem := systray.AddMenuItem("    Uptime: Loading...", "")
    
    cpuItem.Hide()
    ramItem.Hide()
    diskItem.Hide()
    loadItem.Hide()
    uptimeItem.Hide()
    
    systemDetailsItems = append(systemDetailsItems, cpuItem, ramItem, diskItem, loadItem, uptimeItem)
    
    systray.AddSeparator()
    
    // Create unified processes & containers section
    systray.AddMenuItem("📊 Processes & Containers", "")
    
    // Pre-create monitor items (support up to 6 total items)
    for i := 0; i < 6; i++ {
        item := systray.AddMenuItem(fmt.Sprintf("  Item %d", i+1), "")
        item.Hide()
        monitorMenuItems = append(monitorMenuItems, item)
        
        // Create action items for each monitor item  
        var actions []*systray.MenuItem
        killAction := systray.AddMenuItem(fmt.Sprintf("    ❌ Kill/Stop"), "")
        restartAction := systray.AddMenuItem(fmt.Sprintf("    🔄 Restart"), "")
        openAction := systray.AddMenuItem(fmt.Sprintf("    🌐 Open"), "")
        autoRestartAction := systray.AddMenuItem(fmt.Sprintf("    🤖 Auto-Restart"), "")
        crashLogsAction := systray.AddMenuItem(fmt.Sprintf("    📋 View Crash Logs"), "")
        clearCrashAction := systray.AddMenuItem(fmt.Sprintf("    🧹 Clear Crashes"), "")
        
        killAction.Hide()
        restartAction.Hide()
        openAction.Hide()
        autoRestartAction.Hide()
        crashLogsAction.Hide()
        clearCrashAction.Hide()
        
        actions = append(actions, killAction, restartAction, openAction, autoRestartAction, crashLogsAction, clearCrashAction)
        actionMenuItems = append(actionMenuItems, actions)
        
        // Create detail items for each monitor item (hidden by default)
        var details []*systray.MenuItem
        uptimeDetail := systray.AddMenuItem("      ⏱️ Uptime: Loading...", "")
        memoryDetail := systray.AddMenuItem("      🧠 Memory: Loading...", "")
        commandDetail := systray.AddMenuItem("      ⚙️ Command: Loading...", "")
        crashDetail := systray.AddMenuItem("      📊 Crashes: Loading...", "")
        
        uptimeDetail.Hide()
        memoryDetail.Hide()
        commandDetail.Hide()
        crashDetail.Hide()
        
        details = append(details, uptimeDetail, memoryDetail, commandDetail, crashDetail)
        detailMenuItems = append(detailMenuItems, details)
    }
    
    systray.AddSeparator()
    mAllCrashLogs := systray.AddMenuItem("📋 View All Crash Logs", "Show summary of all crashes")
    
    // Settings menu (expandable)
    settingsMenuItem = systray.AddMenuItem("▶ ⚙️ Settings", "Click to expand settings")
    
    // Create settings submenu items (hidden by default) - No tooltips to avoid conflicts
    processToggle := systray.AddMenuItem("    ✅ Process Monitoring", "")
    dockerToggle := systray.AddMenuItem("    ✅ Docker Monitoring", "")
    systemToggle := systray.AddMenuItem("    ✅ System Monitoring", "")
    crashToggle := systray.AddMenuItem("    ✅ Crash Detection", "")
    autoRestartToggle := systray.AddMenuItem("    ❌ Auto-Restart", "")
    sep1 := systray.AddMenuItem("    ━━━━━━━━━━━━━━━━━━━━━", "")
    sep1.Disable()
    addPortItem := systray.AddMenuItem("    ➕ Add Custom Port", "")
    removePortItem := systray.AddMenuItem("    ➖ Remove Custom Port", "")
    sep2 := systray.AddMenuItem("    ━━━━━━━━━━━━━━━━━━━━━", "")
    sep2.Disable()
    refreshIntervalItem := systray.AddMenuItem("    ⚡ Refresh: 1s", "")
    resetConfigItem := systray.AddMenuItem("    🔄 Reset Settings", "")
    
    // Hide settings items initially
    processToggle.Hide()
    dockerToggle.Hide()
    systemToggle.Hide()
    crashToggle.Hide()
    autoRestartToggle.Hide()
    sep1.Hide()
    addPortItem.Hide()
    removePortItem.Hide()
    sep2.Hide()
    refreshIntervalItem.Hide()
    resetConfigItem.Hide()
    
    // Store settings items for easy access
    settingsItems = []*systray.MenuItem{
        processToggle, dockerToggle, systemToggle, crashToggle, autoRestartToggle,
        sep1, addPortItem, removePortItem, sep2, refreshIntervalItem, resetConfigItem,
    }
    
    systray.AddSeparator()
    mQuit := systray.AddMenuItem("❌ Quit", "Quit")

    // Start monitoring with 1-second refresh
    go updateTrayFast()
    
    // Handle menu actions
    go func() {
        for {
            select {
            case <-systemResourcesItem.ClickedCh:
                toggleSystemResources()
            case <-mAllCrashLogs.ClickedCh:
                showAllCrashLogs()
            case <-settingsMenuItem.ClickedCh:
                toggleSettings()
            case <-processToggle.ClickedCh:
                toggleProcessMonitoringTray()
            case <-dockerToggle.ClickedCh:
                toggleDockerMonitoringTray()
            case <-systemToggle.ClickedCh:
                toggleSystemMonitoringTray()
            case <-crashToggle.ClickedCh:
                toggleCrashDetectionTray()
            case <-autoRestartToggle.ClickedCh:
                toggleAutoRestartTray()
            case <-addPortItem.ClickedCh:
                showQuickAddPortDialog()
            case <-removePortItem.ClickedCh:
                showQuickRemovePortDialog()
            case <-refreshIntervalItem.ClickedCh:
                showRefreshIntervalDialog()
            case <-resetConfigItem.ClickedCh:
                showResetConfigDialog()
            case <-mQuit.ClickedCh:
                systray.Quit()
                return
            }
        }
    }()
    
    // Handle action button clicks
    for i, actions := range actionMenuItems {
        go handleActionClicks(i, actions)
    }
    
    // Handle main process item clicks for expansion
    for i, item := range monitorMenuItems {
        go handleProcessExpansion(i, item)
    }
}

func handleActionClicks(index int, actions []*systray.MenuItem) {
    killAction := actions[0]        // ❌ Kill/Stop
    restartAction := actions[1]     // 🔄 Restart
    openAction := actions[2]        // 🌐 Open
    autoRestartAction := actions[3] // 🤖 Auto-Restart
    crashLogsAction := actions[4]   // 📋 View Crash Logs
    clearCrashAction := actions[5]  // 🧹 Clear Crashes
    
    go func() {
        for {
            <-killAction.ClickedCh
            if index < len(currentItems) {
                item := currentItems[index]
                if item.Type == "process" {
                    killProcessSilent(item.PID, item.Name)
                } else if item.Type == "container" {
                    stopContainerSilent(item.Name)
                }
                time.Sleep(500 * time.Millisecond)
            }
        }
    }()
    
    go func() {
        for {
            <-restartAction.ClickedCh
            if index < len(currentItems) {
                item := currentItems[index]
                if item.Type == "process" {
                    restartProcess(item.PID, item.Name, item.Port)
                } else if item.Type == "container" {
                    restartContainer(item.Name)
                }
                time.Sleep(1 * time.Second)
            }
        }
    }()
    
    go func() {
        for {
            <-openAction.ClickedCh
            if index < len(currentItems) {
                item := currentItems[index]
                if item.Port != "" {
                    openLocalhost(item.Port)
                }
            }
        }
    }()
    
    go func() {
        for {
            <-autoRestartAction.ClickedCh
            if index < len(currentItems) {
                item := currentItems[index]
                port := item.Port
                if port == "" {
                    port = item.Name
                }
                stats := getCrashStats(port)
                newState := true
                if stats != nil && stats.AutoRestart {
                    newState = false // Toggle off
                }
                setAutoRestart(port, newState)
            }
        }
    }()
    
    go func() {
        for {
            <-crashLogsAction.ClickedCh
            if index < len(currentItems) {
                item := currentItems[index]
                port := item.Port
                if port == "" {
                    port = item.Name
                }
                showCrashLogs(port)
            }
        }
    }()
    
    go func() {
        for {
            <-clearCrashAction.ClickedCh
            if index < len(currentItems) {
                item := currentItems[index]
                port := item.Port
                if port == "" {
                    port = item.Name
                }
                clearCrashHistory(port)
            }
        }
    }()
}

func onExit() {
    fmt.Println("DevMonitor tray exited")
}

// Toggle system resources section
func toggleSystemResources() {
    systemExpanded = !systemExpanded
    
    if systemExpanded {
        systemResourcesItem.SetTitle("▼ 💻 System Resources")
        // Show system detail items
        for _, item := range systemDetailsItems {
            item.Show()
        }
    } else {
        systemResourcesItem.SetTitle("▶ 💻 System Resources")
        // Hide system detail items
        for _, item := range systemDetailsItems {
            item.Hide()
        }
    }
}

// Update system resources display
func updateSystemResourcesDisplay() {
    config := getConfig()
    
    // Check if system monitoring is enabled
    if !config.EnableSystemMonitoring {
        systemResourcesItem.SetTitle("💻 System Resources (Disabled)")
        systemResourcesItem.SetTooltip("System monitoring is disabled in settings")
        
        // Hide system detail items if they're shown
        if systemExpanded {
            for _, item := range systemDetailsItems {
                item.Hide()
            }
            systemExpanded = false
            systemResourcesItem.SetTitle("▶ 💻 System Resources (Disabled)")
        }
        return
    }
    
    resources := getSystemResources()
    
    if !systemExpanded {
        // Update collapsed view - show summary in main item with rich tooltip
        summary := fmt.Sprintf("💻 System Resources [CPU: %.1f%% | RAM: %.1fGB]", 
            resources.CPUUsage, resources.RAMUsage)
        systemResourcesItem.SetTitle(summary)
        
        // Simple system tooltip
        systemTooltip := fmt.Sprintf(`💻 CPU %.1f%% | 🧠 RAM %.1f/%.1fGB | 💾 Disk %.1f/%.1fGB`, 
            resources.CPUUsage, resources.RAMUsage, resources.RAMTotal, resources.DiskUsage, resources.DiskTotal)
            
        systemResourcesItem.SetTooltip(systemTooltip)
        return
    }
    
    // Update expanded view
    systemResourcesItem.SetTitle("▼ 💻 System Resources")
    
    if len(systemDetailsItems) >= 5 {
        // CPU
        cpuLevel := getResourceLevel(resources.CPUUsage, 100.0)
        cpuBar := getResourceBar(resources.CPUUsage, 100.0, 8)
        systemDetailsItems[0].SetTitle(fmt.Sprintf("    %s CPU: %s %.1f%%", 
            cpuLevel, cpuBar, resources.CPUUsage))
        
        // RAM
        ramLevel := getResourceLevel(resources.RAMUsage, resources.RAMTotal)
        ramBar := getResourceBar(resources.RAMUsage, resources.RAMTotal, 8)
        systemDetailsItems[1].SetTitle(fmt.Sprintf("    %s RAM: %s %.1f/%.1fGB", 
            ramLevel, ramBar, resources.RAMUsage, resources.RAMTotal))
        
        // Disk
        diskLevel := getResourceLevel(resources.DiskUsage, resources.DiskTotal)
        diskBar := getResourceBar(resources.DiskUsage, resources.DiskTotal, 8)
        systemDetailsItems[2].SetTitle(fmt.Sprintf("    %s Disk: %s %.1f/%.1fGB", 
            diskLevel, diskBar, resources.DiskUsage, resources.DiskTotal))
        
        // Load Average
        systemDetailsItems[3].SetTitle(fmt.Sprintf("    ⚖️ Load: %s", resources.LoadAvg))
        
        // Uptime & Processes
        systemDetailsItems[4].SetTitle(fmt.Sprintf("    ⏰ Uptime: %s (%d processes)", 
            resources.Uptime, resources.Processes))
    }
}

// Handle process expansion (clicking on main process item)
func handleProcessExpansion(index int, item *systray.MenuItem) {
    for {
        <-item.ClickedCh
        processExpanded[index] = !processExpanded[index]
        updateProcessDetails(index, MonitorItem{}) // Force update
    }
}

// Update process detail items
func updateProcessDetails(index int, monitorItem MonitorItem) {
    if index >= len(detailMenuItems) {
        return
    }
    
    details := detailMenuItems[index]
    expanded := processExpanded[index]
    
    if !expanded || len(currentItems) <= index {
        // Hide details when collapsed or no process
        for _, detail := range details {
            detail.Hide()
        }
        return
    }
    
    // Show and update details when expanded
    if len(details) >= 4 && index < len(currentItems) {
        item := currentItems[index]
        
        // Uptime detail
        uptime := getProcessUptime(item.PID)
        if uptime == "" || uptime == "unknown" {
            uptime = "N/A"
        }
        details[0].SetTitle(fmt.Sprintf("      ⏱️ Uptime: %s", uptime))
        details[0].Show()
        
        // Memory detail (enhanced)
        details[1].SetTitle(fmt.Sprintf("      🧠 Memory: %s", item.MemoryUsage))
        details[1].Show()
        
        // Command detail
        command := getProcessCommand(item.PID)
        if command == "" {
            if item.Type == "container" {
                command = fmt.Sprintf("docker run %s", item.Image)
            } else {
                command = "N/A"
            }
        }
        // Truncate long commands
        if len(command) > 50 {
            command = command[:47] + "..."
        }
        details[2].SetTitle(fmt.Sprintf("      ⚙️ Command: %s", command))
        details[2].Show()
        
        // Crash detail
        port := item.Port
        if port == "" {
            port = item.Name
        }
        crashStats := getCrashStats(port)
        crashInfo := "No crashes"
        if crashStats != nil && crashStats.TotalCrashes > 0 {
            indicator := getCrashIndicator(crashStats.TotalCrashes, crashStats.LastCrash)
            crashInfo = fmt.Sprintf("%s %d crashes", indicator, crashStats.TotalCrashes)
        }
        details[3].SetTitle(fmt.Sprintf("      📊 Crashes: %s", crashInfo))
        details[3].Show()
    }
}

func updateTrayFast() {
    for {
        updateTrayStatus()
        time.Sleep(1 * time.Second) // 1-second refresh
    }
}

func updateTrayStatus() {
    newItems := getAllMonitorItems()
    
    // Update crash detection (if enabled)
    config := getConfig()
    if config.EnableCrashDetection {
        updateCrashDetection(newItems)
    }
    
    currentItems = newItems
    
    // Update system resources
    updateSystemResourcesDisplay()

    // Update tray icon
    if len(currentItems) > 0 {
        systray.SetTitle("🔴")
        tooltip := fmt.Sprintf("DevMonitor - %d active items", len(currentItems))
        systray.SetTooltip(tooltip)
    } else {
        systray.SetTitle("⚪")
        systray.SetTooltip("DevMonitor - No active processes")
    }
    
    // Update monitor menu items with new format
    for i, item := range monitorMenuItems {
        if i < len(currentItems) {
            monitorItem := currentItems[i]
            
            var label string
            var tooltip string
            
            // Get crash info
            port := monitorItem.Port
            if port == "" {
                port = monitorItem.Name
            }
            crashStats := getCrashStats(port)
            crashIndicator := ""
            if crashStats != nil && crashStats.TotalCrashes > 0 {
                crashIndicator = getCrashIndicator(crashStats.TotalCrashes, crashStats.LastCrash) + " "
            }
            
            // Add crash indicator if exists
            
            if monitorItem.Type == "process" {
                cpuIndicator := getCPUIndicator(monitorItem.CPUUsage)
                label = fmt.Sprintf("  %s🔴 Port %s: %s [%.1f%% CPU | %s]", 
                    crashIndicator, monitorItem.Port, monitorItem.Name, monitorItem.CPUUsage, monitorItem.MemoryUsage)
                
                // Rich tooltip with detailed info
                uptime := getProcessUptime(monitorItem.PID)
                if uptime == "" || uptime == "unknown" {
                    uptime = "N/A"
                }
                command := getProcessCommand(monitorItem.PID)
                if command == "" {
                    command = "N/A"
                } else if len(command) > 80 {
                    command = command[:77] + "..."
                }
                crashSummary := getCrashSummary(port)
                
                tooltip = fmt.Sprintf(`%s %s (Port %s)
💻 %.1f%% CPU | 🧠 %s | ⏱️ %s
⚙️ %s
🚨 %s`, 
                    cpuIndicator, monitorItem.Name, monitorItem.Port, 
                    monitorItem.CPUUsage, monitorItem.MemoryUsage, uptime, command, crashSummary)
                    
            } else {
                cpuIndicator := getCPUIndicator(monitorItem.CPUUsage)
                portInfo := ""
                if monitorItem.Port != "" {
                    portInfo = fmt.Sprintf("Port %s: ", monitorItem.Port)
                }
                label = fmt.Sprintf("  %s🐳 %s%s [%.1f%% CPU | %s]", 
                    crashIndicator, portInfo, monitorItem.Name, monitorItem.CPUUsage, monitorItem.MemoryUsage)
                
                // Rich tooltip for containers
                crashSummary := getCrashSummary(port)
                
                tooltip = fmt.Sprintf(`%s %s (Port %s)
🐳 %s | 📋 %s
💻 %.1f%% CPU | 🧠 %s
🚨 %s`, 
                    cpuIndicator, monitorItem.Name, monitorItem.Port,
                    monitorItem.Image, monitorItem.Status,
                    monitorItem.CPUUsage, monitorItem.MemoryUsage, crashSummary)
            }
            
            item.SetTitle(label)
            item.SetTooltip(tooltip)
            item.Show()
            
            // Show/update action items
            actions := actionMenuItems[i]
            actions[0].SetTitle("    ❌ Kill/Stop")
            actions[1].SetTitle("    🔄 Restart")
            actions[2].SetTitle("    🌐 Open")
            
            // Auto-restart toggle
            autoRestartEnabled := crashStats != nil && crashStats.AutoRestart
            if autoRestartEnabled {
                actions[3].SetTitle("    🤖 Auto-Restart (ON)")
            } else {
                actions[3].SetTitle("    🤖 Auto-Restart (OFF)")
            }
            
            // Crash logs (only show if there are crashes)
            if crashStats != nil && crashStats.TotalCrashes > 0 {
                actions[4].SetTitle("    📋 View Crash Logs")
                actions[4].Show()
                actions[5].SetTitle(fmt.Sprintf("    🧹 Clear Crashes (%d)", crashStats.TotalCrashes))
                actions[5].Show()
            } else {
                actions[4].Hide()
                actions[5].Hide()
            }
            
            actions[0].Show() // Kill/Stop
            actions[1].Show() // Restart
            actions[3].Show() // Auto-Restart
            
            if monitorItem.Port != "" {
                actions[2].Show() // Only show Open if there's a port
            } else {
                actions[2].Hide()
            }
            
            // Update process details
            updateProcessDetails(i, monitorItem)
            
        } else {
            item.Hide()
            // Hide action items too
            if i < len(actionMenuItems) {
                actions := actionMenuItems[i]
                for _, action := range actions {
                    action.Hide()
                }
            }
            // Hide detail items too
            if i < len(detailMenuItems) {
                details := detailMenuItems[i]
                for _, detail := range details {
                    detail.Hide()
                }
            }
        }
    }
}


// Kill a process by PID
func killProcess(pid string, name string) {
    fmt.Printf("Killing process %s (PID: %s)...\n", name, pid)
    cmd := exec.Command("kill", pid)
    err := cmd.Run()
    if err != nil {
        fmt.Printf("Failed to kill process %s: %v\n", name, err)
        // Try force kill
        cmd = exec.Command("kill", "-9", pid)
        err = cmd.Run()
        if err != nil {
            fmt.Printf("Failed to force kill process %s: %v\n", name, err)
        } else {
            fmt.Printf("Force killed process %s\n", name)
        }
    } else {
        fmt.Printf("Successfully killed process %s\n", name)
    }
}

// Stop a Docker container
func stopContainer(containerName string) {
    fmt.Printf("Stopping Docker container %s...\n", containerName)
    cmd := exec.Command("docker", "stop", containerName)
    err := cmd.Run()
    if err != nil {
        fmt.Printf("Failed to stop container %s: %v\n", containerName, err)
    } else {
        fmt.Printf("Successfully stopped container %s\n", containerName)
    }
}

// Silent versions - no console output
func killProcessSilent(pid string, name string) {
    exec.Command("kill", pid).Run()
}

func stopContainerSilent(containerName string) {
    exec.Command("docker", "stop", containerName).Run()
}

// Toggle settings menu expansion
func toggleSettings() {
    settingsExpanded = !settingsExpanded
    
    if settingsExpanded {
        // Show settings items
        settingsMenuItem.SetTitle("▼ ⚙️ Settings")
        for _, item := range settingsItems {
            item.Show()
        }
        // Update settings display with current values
        updateSettingsDisplay()
    } else {
        // Hide settings items
        settingsMenuItem.SetTitle("▶ ⚙️ Settings")
        for _, item := range settingsItems {
            item.Hide()
        }
    }
}

// Update settings display with current config values
func updateSettingsDisplay() {
    config := getConfig()
    
    // Update toggle displays (indices adjusted for separators)
    // [0-4: toggles, 5: sep1, 6-7: port items, 8: sep2, 9-10: other items]
    if len(settingsItems) >= 11 {
        settingsItems[0].SetTitle(fmt.Sprintf("    %s Process Monitoring", getToggleIcon(config.EnableProcessMonitoring)))
        settingsItems[1].SetTitle(fmt.Sprintf("    %s Docker Monitoring", getToggleIcon(config.EnableDockerMonitoring)))
        settingsItems[2].SetTitle(fmt.Sprintf("    %s System Monitoring", getToggleIcon(config.EnableSystemMonitoring)))
        settingsItems[3].SetTitle(fmt.Sprintf("    %s Crash Detection", getToggleIcon(config.EnableCrashDetection)))
        settingsItems[4].SetTitle(fmt.Sprintf("    %s Auto-Restart", getToggleIcon(config.EnableAutoRestart)))
        
        // Update refresh interval display (index 9)
        settingsItems[9].SetTitle(fmt.Sprintf("    ⚡ Refresh: %ds", config.RefreshInterval))
    }
}

// Get toggle icon based on boolean value
func getToggleIcon(enabled bool) string {
    if enabled {
        return "✅"
    }
    return "❌"
}


// Tray-based toggle functions
func toggleProcessMonitoringTray() {
    config := getConfig()
    toggleFeature("process_monitoring", !config.EnableProcessMonitoring)
    updateSettingsDisplay()
}

func toggleDockerMonitoringTray() {
    config := getConfig()
    toggleFeature("docker_monitoring", !config.EnableDockerMonitoring)
    updateSettingsDisplay()
}

func toggleSystemMonitoringTray() {
    config := getConfig()
    toggleFeature("system_monitoring", !config.EnableSystemMonitoring)
    updateSettingsDisplay()
}

func toggleCrashDetectionTray() {
    config := getConfig()
    toggleFeature("crash_detection", !config.EnableCrashDetection)
    updateSettingsDisplay()
}

func toggleAutoRestartTray() {
    config := getConfig()
    toggleFeature("auto_restart", !config.EnableAutoRestart)
    updateSettingsDisplay()
}

// Native macOS dialog functions using AppleScript
func showAddPortDialog() {
    go func() {
        port, err := showInputDialog("Add Custom Port", "Enter port number (1-65535):", "3001")
        if err != nil {
            return // User cancelled
        }
        
        portNum, err := validatePort(port)
        if err != nil {
            showErrorDialog("Invalid Port", fmt.Sprintf("Error: %v", err))
            return
        }
        
        err = addCustomPort(portNum)
        if err != nil {
            showErrorDialog("Port Error", fmt.Sprintf("Could not add port: %v", err))
            return
        }
        
        showInfoDialog("Success", fmt.Sprintf("Added port %d to monitoring", portNum))
        updateSettingsDisplay()
    }()
}

func showRemovePortDialog() {
    go func() {
        config := getConfig()
        if len(config.CustomPorts) == 0 {
            showInfoDialog("No Custom Ports", "No custom ports are configured to remove.")
            return
        }
        
        // Create port list for dialog
        portList := fmt.Sprintf("%v", config.CustomPorts)
        port, err := showInputDialog("Remove Custom Port", 
            fmt.Sprintf("Custom ports: %s\nEnter port to remove:", portList), "")
        if err != nil {
            return // User cancelled
        }
        
        portNum, err := validatePort(port)
        if err != nil {
            showErrorDialog("Invalid Port", fmt.Sprintf("Error: %v", err))
            return
        }
        
        err = removeCustomPort(portNum)
        if err != nil {
            showErrorDialog("Port Error", fmt.Sprintf("Could not remove port: %v", err))
            return
        }
        
        showInfoDialog("Success", fmt.Sprintf("Removed port %d from monitoring", portNum))
        updateSettingsDisplay()
    }()
}

func showRefreshIntervalDialog() {
    go func() {
        current := getConfig().RefreshInterval
        interval, err := showInputDialog("Set Refresh Interval", 
            fmt.Sprintf("Current: %d seconds\nEnter new interval (1-60):", current), 
            fmt.Sprintf("%d", current))
        if err != nil {
            return // User cancelled
        }
        
        intervalNum, err := validateInterval(interval)
        if err != nil {
            showErrorDialog("Invalid Interval", fmt.Sprintf("Error: %v", err))
            return
        }
        
        err = setRefreshInterval(intervalNum)
        if err != nil {
            showErrorDialog("Settings Error", fmt.Sprintf("Could not set interval: %v", err))
            return
        }
        
        showInfoDialog("Success", fmt.Sprintf("Set refresh interval to %d seconds.\nRestart DevMonitor for changes to take effect.", intervalNum))
        updateSettingsDisplay()
    }()
}

func showResetConfigDialog() {
    go func() {
        result, err := showConfirmDialog("Reset Settings", 
            "This will reset ALL settings to defaults.\nThis cannot be undone.\n\nAre you sure?")
        if err != nil || !result {
            return // User cancelled or said no
        }
        
        err = resetConfig()
        if err != nil {
            showErrorDialog("Reset Error", fmt.Sprintf("Could not reset config: %v", err))
            return
        }
        
        showInfoDialog("Settings Reset", "Configuration reset to defaults.\nRestart DevMonitor for changes to take effect.")
        updateSettingsDisplay()
    }()
}

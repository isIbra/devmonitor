package main

import (
    "fmt"
    "os/exec"
    "strconv"
    "strings"
)

// SystemResources represents overall system resource usage
type SystemResources struct {
    CPUUsage    float64
    RAMUsage    float64
    RAMTotal    float64
    DiskUsage   float64
    DiskTotal   float64
    LoadAvg     string
    Processes   int
    Uptime      string
}

// Get system-wide resource usage
func getSystemResources() SystemResources {
    resources := SystemResources{}
    
    // Get CPU usage
    resources.CPUUsage = getSystemCPU()
    
    // Get RAM usage
    resources.RAMUsage, resources.RAMTotal = getSystemRAM()
    
    // Get disk usage
    resources.DiskUsage, resources.DiskTotal = getSystemDisk()
    
    // Get load average
    resources.LoadAvg = getLoadAverage()
    
    // Get process count
    resources.Processes = getProcessCount()
    
    // Get system uptime
    resources.Uptime = getSystemUptime()
    
    return resources
}

// Get system CPU usage percentage
func getSystemCPU() float64 {
    // Use top command to get CPU usage
    cmd := exec.Command("top", "-l", "1", "-s", "0", "-n", "0")
    output, err := cmd.Output()
    if err != nil {
        return 0.0
    }
    
    lines := strings.Split(string(output), "\n")
    for _, line := range lines {
        if strings.Contains(line, "CPU usage:") {
            // Parse "CPU usage: 12.34% user, 5.67% sys, 81.99% idle"
            parts := strings.Split(line, ",")
            if len(parts) > 2 {
                idlePart := strings.TrimSpace(parts[2])
                if strings.Contains(idlePart, "% idle") {
                    idleStr := strings.Split(idlePart, "%")[0]
                    idle, err := strconv.ParseFloat(idleStr, 64)
                    if err == nil {
                        return 100.0 - idle // CPU usage = 100 - idle
                    }
                }
            }
        }
    }
    
    return 0.0
}

// Get system RAM usage (returns used GB, total GB)
func getSystemRAM() (float64, float64) {
    cmd := exec.Command("memory_pressure")
    output, err := cmd.Output()
    if err != nil {
        // Fallback to vm_stat
        return getRAMViaVMStat()
    }
    
    lines := strings.Split(string(output), "\n")
    for _, line := range lines {
        if strings.Contains(line, "Pages free:") {
            // Parse memory info from memory_pressure output
            // This is a simplified version
            return getRAMViaVMStat()
        }
    }
    
    return 0.0, 0.0
}

// Fallback RAM detection using vm_stat
func getRAMViaVMStat() (float64, float64) {
    cmd := exec.Command("vm_stat")
    output, err := cmd.Output()
    if err != nil {
        return 0.0, 0.0
    }
    
    lines := strings.Split(string(output), "\n")
    var free, active, inactive, speculative, wiredDown float64
    pageSize := 4096.0 // macOS page size in bytes
    
    for _, line := range lines {
        if strings.Contains(line, "Pages free:") {
            free = parseVMStatValue(line)
        } else if strings.Contains(line, "Pages active:") {
            active = parseVMStatValue(line)
        } else if strings.Contains(line, "Pages inactive:") {
            inactive = parseVMStatValue(line)
        } else if strings.Contains(line, "Pages speculative:") {
            speculative = parseVMStatValue(line)
        } else if strings.Contains(line, "Pages wired down:") {
            wiredDown = parseVMStatValue(line)
        }
    }
    
    totalPages := free + active + inactive + speculative + wiredDown
    usedPages := active + inactive + speculative + wiredDown
    
    totalGB := (totalPages * pageSize) / (1024 * 1024 * 1024)
    usedGB := (usedPages * pageSize) / (1024 * 1024 * 1024)
    
    return usedGB, totalGB
}

// Parse vm_stat value (e.g. "Pages free: 123456." -> 123456)
func parseVMStatValue(line string) float64 {
    parts := strings.Split(line, ":")
    if len(parts) != 2 {
        return 0
    }
    
    valueStr := strings.TrimSpace(parts[1])
    valueStr = strings.TrimSuffix(valueStr, ".")
    
    value, err := strconv.ParseFloat(valueStr, 64)
    if err != nil {
        return 0
    }
    
    return value
}

// Get disk usage for root partition (returns used GB, total GB)
func getSystemDisk() (float64, float64) {
    cmd := exec.Command("df", "-h", "/")
    output, err := cmd.Output()
    if err != nil {
        return 0.0, 0.0
    }
    
    lines := strings.Split(string(output), "\n")
    if len(lines) < 2 {
        return 0.0, 0.0
    }
    
    // Parse df output: "Filesystem Size Used Avail Capacity iused ifree %iused Mounted"
    fields := strings.Fields(lines[1])
    if len(fields) < 4 {
        return 0.0, 0.0
    }
    
    totalStr := strings.TrimSuffix(fields[1], "G")
    usedStr := strings.TrimSuffix(fields[2], "G")
    
    total, err1 := strconv.ParseFloat(totalStr, 64)
    used, err2 := strconv.ParseFloat(usedStr, 64)
    
    if err1 != nil || err2 != nil {
        return 0.0, 0.0
    }
    
    return used, total
}

// Get load average
func getLoadAverage() string {
    cmd := exec.Command("uptime")
    output, err := cmd.Output()
    if err != nil {
        return "unknown"
    }
    
    uptimeStr := string(output)
    if strings.Contains(uptimeStr, "load averages:") {
        parts := strings.Split(uptimeStr, "load averages:")
        if len(parts) == 2 {
            return strings.TrimSpace(parts[1])
        }
    }
    
    return "unknown"
}

// Get total number of processes
func getProcessCount() int {
    cmd := exec.Command("ps", "ax")
    output, err := cmd.Output()
    if err != nil {
        return 0
    }
    
    lines := strings.Split(string(output), "\n")
    return len(lines) - 1 // Subtract header line
}

// Get system uptime
func getSystemUptime() string {
    cmd := exec.Command("uptime")
    output, err := cmd.Output()
    if err != nil {
        return "unknown"
    }
    
    uptimeStr := strings.TrimSpace(string(output))
    
    // Parse uptime output: "14:23  up 5 days, 12:34, 2 users, load averages: 1.23 1.45 1.67"
    if strings.Contains(uptimeStr, " up ") {
        parts := strings.Split(uptimeStr, " up ")
        if len(parts) >= 2 {
            uptimePart := strings.Split(parts[1], ",")[0]
            return strings.TrimSpace(uptimePart)
        }
    }
    
    return "unknown"
}

// Get resource level indicator
func getResourceLevel(usage, total float64) string {
    if total == 0 {
        return "🟢"
    }
    
    percentage := (usage / total) * 100
    
    if percentage > 80 {
        return "🔴" // High usage
    } else if percentage > 50 {
        return "🟡" // Medium usage
    }
    
    return "🟢" // Low usage
}

// Get resource bar (text-based progress bar)
func getResourceBar(usage, total float64, width int) string {
    if total == 0 {
        return strings.Repeat("░", width)
    }
    
    percentage := usage / total
    filled := int(percentage * float64(width))
    
    if filled > width {
        filled = width
    }
    
    bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
    return bar
}

// Format bytes to human readable
func formatBytes(bytes float64) string {
    const unit = 1024
    if bytes < unit {
        return fmt.Sprintf("%.1fB", bytes)
    }
    div, exp := int64(unit), 0
    for n := bytes / unit; n >= unit; n /= unit {
        div *= unit
        exp++
    }
    return fmt.Sprintf("%.1f%c", bytes/float64(div), "KMGTPE"[exp])
}
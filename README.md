# DevMonitor

**Professional Development Process Monitor for macOS**

![DevMonitor](https://img.shields.io/badge/platform-macOS-blue)
![Go](https://img.shields.io/badge/go-1.21+-00ADD8)
![License](https://img.shields.io/badge/license-MIT-green)

DevMonitor is a native macOS menu bar application that monitors your development processes, Docker containers, and system resources with beautiful hover tooltips and native dialogs.

## ✨ Features

- **🔍 Real-time Monitoring** - Track development processes and Docker containers
- **⚡ System Resources** - Live CPU, RAM, and Disk usage with progress bars
- **🚨 Crash Detection** - Automatic detection with forensic logging and auto-restart
- **🎯 Smart Process Management** - Kill, restart, and browser opening for localhost apps
- **⚙️ Professional Settings** - Native macOS dialogs for all configuration
- **📊 Rich Tooltips** - Hover for detailed process information (like Microsoft Teams)
- **🏠 Menu Bar Native** - Clean, professional macOS tray integration
- **🔧 Custom Ports** - Add any port with easy-to-use dialogs
- **💾 Persistent Config** - All settings saved automatically
- **📱 Zero Dependencies** - Single 4MB binary, no external requirements

## 🚀 Installation

### Homebrew (Recommended)
```bash
brew tap ibrahem-softwareeng/devmonitor
brew install devmonitor
devmonitor
```
> After installation, `devmonitor` will be available in your PATH. The app runs in your menu bar.

### Manual Download
```bash
# Download latest release
curl -L https://github.com/ibrahem-softwareeng/devmonitor/releases/latest/download/devmonitor-darwin-universal -o devmonitor
chmod +x devmonitor
./devmonitor
```

### Build from Source
```bash
git clone https://github.com/ibrahem-softwareeng/devmonitor.git
cd devmonitor
make build
./dist/devmonitor
```

## ⚡ Quick Start

1. **Install**: `brew tap ibrahem-softwareeng/devmonitor && brew install devmonitor`
2. **Run**: `devmonitor` (app appears in menu bar)
3. **Click**: The menu bar icon to see your dev processes
4. **Hover**: Over any item for detailed information
5. **Settings**: Click "⚙️ Settings" to customize ports and features

## 📖 Usage

### Start DevMonitor
```bash
# Start the menu bar app
devmonitor

# Show version
devmonitor --version

# Show help
devmonitor --help
```

### Using the Interface

1. **Menu Bar Icon** - Look for ⚪/🔴 icon in your menu bar
2. **Click Icon** - Opens the main monitoring interface
3. **Hover Items** - Rich tooltips with detailed information
4. **Settings Menu** - Click "⚙️ Settings" to expand configuration
5. **Toggle Features** - Click any setting to enable/disable instantly

### Settings & Configuration

- **➕ Add Custom Port** - Native dialog with common port selection
- **🔄 Toggle Monitoring** - Enable/disable processes, Docker, system monitoring
- **⚡ Refresh Rate** - Adjust update interval (1-60 seconds)
- **🚨 Crash Detection** - Auto-restart crashed processes
- **📊 Feature Toggles** - Control every monitoring aspect

## 🎯 What DevMonitor Monitors

### Default Ports
- `3000` - React, Next.js
- `8080` - Spring Boot, Tomcat  
- `8000` - Django, Python servers
- `5432` - PostgreSQL
- `3306` - MySQL
- `6379` - Redis
- `27017` - MongoDB
- `9200` - Elasticsearch
- `5173` - Vite dev server
- `4000` - Phoenix, Elixir

### System Resources
- **CPU Usage** - Real-time percentage with visual bars
- **RAM Usage** - Used/total memory with smart formatting
- **Disk Usage** - Root partition usage
- **Load Average** - System load indicators
- **Process Count** - Total running processes

### Docker Integration
- **Container Detection** - Running containers with port mapping
- **Resource Monitoring** - CPU/Memory usage per container
- **Container Management** - Start, stop, restart containers

## 📁 File Locations

- **Config**: `~/.devmonitor/config.json`
- **Crash Logs**: `~/.devmonitor/crashes.json`

## 🗑️ Uninstallation

### Homebrew
```bash
brew uninstall devmonitor
brew untap ibrahem-softwareeng/devmonitor
```

### Remove Configuration
```bash
rm -rf ~/.devmonitor
```

## 🔧 Development

### Requirements
- Go 1.21+
- macOS 10.15+
- Xcode Command Line Tools

### Build
```bash
make build
# or use the build script
./build.sh
```

### Run Development
```bash
go run *.go
```

## 🎨 Design Philosophy

**Hover for details, click for actions** - Like professional macOS apps  
**Real-time everything** - All data updates live every second  
**Silent by default** - No console spam, clean operation  
**Native integration** - Uses macOS dialogs and notifications  
**Single binary** - No runtime dependencies or complex setup  

## 🏆 Why DevMonitor?

Unlike other monitoring tools, DevMonitor focuses specifically on **development workflows**:

✅ **Native macOS Experience** - Not a web app or Electron bloat  
✅ **Developer-Focused** - Monitors what developers actually use  
✅ **Professional Polish** - Rich tooltips, native dialogs, smooth UX  
✅ **Zero Configuration** - Works out of the box, customize if needed  
✅ **Lightweight** - 4MB binary, minimal resource usage  
✅ **Reliable** - Crash detection keeps your dev environment running  

## 📊 Technical Details

- **Language**: Pure Go
- **UI Framework**: Native macOS systray integration
- **Dialogs**: AppleScript for native macOS dialogs
- **Dependencies**: Minimal - only systray library
- **Binary Size**: ~4MB optimized
- **Resource Usage**: <10MB RAM, negligible CPU
- **Update Rate**: Configurable 1-60 seconds

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes
4. Test thoroughly
5. Submit a pull request

## 📝 License

MIT License - see [LICENSE](LICENSE) file

## 🙏 Credits

Built with ❤️ for the macOS development community.

---

**DevMonitor v1.0.0** - Professional Development Process Monitoring Made Simple
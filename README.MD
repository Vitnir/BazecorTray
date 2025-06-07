# BazecorTray

**BazecorTray** is a lightweight cross-platform tray application for interacting with keyboards from Dygma like the Raise or the Defy via its serial API. It runs in the background and allows you to:

- **Select the serial port** connected to your keyboard.
- **Select the active layer** (0–9) with a single click in the tray menu.
- **Send commands** (`version`, `layer.moveTo N`) to the keyboard and display responses in the console.
- **View application info** (name, version, author).
- **Quit** the application cleanly from the tray.

## Features

- **Cross-platform tray icon**: Supports Windows, macOS, and Linux.
- **Serial port enumeration**: Detects available ports and shows USB details (VID:PID, product name).
- **Persistent configuration**: Saves the selected port in `bazecortray-config.json`.
- **Layer management**: Quickly switch layers via nested tray menus.
- **Automatic retries**: Retries commands if the port is busy for up to 5 seconds.
- **Minimal dependencies**: Uses `systray`, `serial`, and Go standard library.

## Installation

1. **Build** the application:
   ```bash
   go build -o bazecortray main.go
   ```
2. **Place** the binary and `icon.png` / `icon.ico` in the same directory.

## Usage

Run the application:

```bash
./bazecortray
```

- It will appear in your system tray.
- Click **📟 Select Port** → choose the serial port.
- Click **🎛️ Select Layer** → pick a layer (default is 2 on Windows/Linux, 0 on macOS).
- Click **ℹ️ Info** to print version and author to the console.
- Click **🚪 Quit** to exit.

## Autostart on Login

### Linux (GNOME, KDE, etc.)

Create `~/.config/autostart/bazecortray.desktop`:

```ini
[Desktop Entry]
Type=Application
Name=BazecorTray
Exec=/full/path/to/bazecortray
X-GNOME-Autostart-enabled=true
```

### macOS

Create `~/Library/LaunchAgents/de.faier.bazecortray.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
    "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
    <string>de.faier.bazecortray</string>
  <key>ProgramArguments</key>
    <array>
      <string>/full/path/to/bazecortray</string>
    </array>
  <key>RunAtLoad</key>
    <true/>
  <key>KeepAlive</key>
    <true/>
</dict>
</plist>
```

Load it:

```bash
launchctl load ~/Library/LaunchAgents/de.faier.bazecortray.plist
```

### Windows

**Registry Method**:

```powershell
New-ItemProperty -Path HKCU:\Software\Microsoft\Windows\CurrentVersion\Run `
  -Name "BazecorTray" -Value "C:\path\to\bazecortray.exe" -PropertyType String -Force
```

**Startup Folder Method**:

Press **Win+R**, type `shell:startup`, and place a shortcut to `bazecortray.exe` there.

## Configuration

- The selected serial port is stored in `bazecortray-config.json`:

  ```json
  {
    "Port": "COM5"
  }
  ```

- You can manually edit this file if needed.

## License

This project is licensed under the [Apache License 2.0](https://www.apache.org/licenses/LICENSE-2.0).

**Attribution Requirement:**  
You must include the following statement in any distribution or derivative work:

> This software includes code by Lars Faier.

Failure to do so violates the terms of the license.

## License File

You should also include a copy of the full Apache License 2.0 text in a `LICENSE` file in your distribution.

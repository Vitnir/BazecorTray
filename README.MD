# BazecorTray

BazecorTray is a system tray application for Windows, macOS and Linux that switches the active layer of a Dygma keyboard (Raise, Defy) with one click. It talks to the keyboard over its USB serial interface using the same text protocol as Dygma's configurator Bazecor, so neither Bazecor nor a keyboard shortcut is needed to change layers.

## Features

- Switch between layers 0 to 9 from the tray menu.
- Apply a per-operating-system default layer at startup, for example layer 2 on Linux and layer 0 on macOS.
- Detect Dygma keyboards automatically by USB vendor ID. If the configured device path no longer exists, the keyboard is searched again at startup and on reconnect.
- Show the connection state and the keyboard firmware version in the tray menu.
- Test the connection from the command line with `--check`, which returns a usable exit code.
- Run as a background service. The process does no polling and only uses CPU when a menu entry is clicked. On the reference Linux system, CPU time stayed at 40 ms after startup with about 20 MB of memory.

## Requirements

- A Dygma keyboard connected via USB.
- A desktop environment with a system tray. On Linux the tray must support the StatusNotifierItem protocol (KDE Plasma does natively; GNOME requires the AppIndicator extension).
- Read and write access to the keyboard's serial device. On Linux this usually means membership in the `dialout` group (Fedora, Debian, Ubuntu) or `uucp` group (Arch Linux).
- Only to build from source: Go 1.27.4 or newer, plus a C toolchain and the tray libraries on Linux and macOS. See [Building and releasing](docs/building.md).

## Getting started

1. Download the archive for your platform from the [latest release](https://github.com/Vitnir/BazecorTray/releases/latest) and extract it. Archives exist for Linux (`amd64`, `arm64`), macOS (`arm64`, `amd64`) and Windows (`amd64`). To build from source instead, see [Building and releasing](docs/building.md). On Linux, the binary needs the GTK 3 and libayatana-appindicator libraries at runtime; desktop distributions usually ship them.

2. Verify that the keyboard is reachable:

   ```bash
   ./bazecortray --check
   ```

   On success the command prints the device path and firmware version, for example `✓ /dev/ttyACM0 answers: v2.2.1`, and exits with code `0`. The Windows binary is built without a console window and prints nothing; use a source build without `-H windowsgui` for this check.

3. Start the tray application:

   ```bash
   ./bazecortray
   ```

To start BazecorTray automatically on Linux, install it as a systemd user service as described in the [Linux service runbook](docs/linux-service.md).

## Usage

### Command line

| Option | Effect | Exit code |
| --- | --- | --- |
| *(none)* | Starts the tray application. | `0` after quitting |
| `--check` | Sends `version` to the keyboard, prints the reply and exits. | `0` if the keyboard answered, `1` otherwise |
| `--setup` | Lists all serial ports, asks for one and stores it in the configuration file. Existing layer profiles are kept. | `1` if no port exists, the input is invalid or saving fails |
| `--version` | Prints the BazecorTray version. | `0` |

Without a configured port and without a detectable Dygma keyboard, BazecorTray starts `--setup` automatically, but only when standard input is a terminal. Started as a service, it opens the tray without a port instead and waits for a selection in the menu.

### Tray menu

The menu labels in the application start with an icon character, for example `🎛️ Layer 2`. This documentation quotes the labels without that prefix.

| Entry | Function |
| --- | --- |
| Status line | Shows the connection state: `Connecting…`, the firmware version (for example `v2.2.1`), `Keyboard not reachable – retry` or `No keyboard – select a port`. Clicking it re-detects the keyboard, reconnects and applies the selected layer again. |
| `Layer 0` to `Layer 9` | Switches the keyboard to the chosen layer. The check mark shows the layer last selected in BazecorTray. |
| `Select Port` | Lists the serial ports found at startup. Choosing one stores it in the configuration file and reconnects. |
| `BazecorTray <version>` | Shows the application version. Not clickable. |
| `Quit` | Exits the application. |

The tooltip of the tray icon shows the selected layer. The layer selection is not saved: after a restart, BazecorTray applies the default layer of the operating system profile again.

## Configuration

BazecorTray stores its configuration in `config.json`:

| Operating system | Path |
| --- | --- |
| Windows | `%APPDATA%\BazecorTray\config.json` (falls back to `%USERPROFILE%\BazecorTray\config.json` if `APPDATA` is not set) |
| macOS, Linux | `$XDG_CONFIG_HOME/bazecortray/config.json`, by default `~/.config/bazecortray/config.json` |

The file is created by `--setup`, by choosing a port in the tray menu, or when automatic detection finds the keyboard on a different port. The directory is created with mode `0700` and the file with mode `0600`.

Example:

```json
{
  "port": "/dev/ttyACM0",
  "profiles": {
    "linux": { "defaultLayer": 2 },
    "macos": { "defaultLayer": 0 },
    "windows": { "defaultLayer": 2 }
  }
}
```

| Key | Meaning | Default |
| --- | --- | --- |
| `port` | Serial device of the keyboard, for example `/dev/ttyACM0` on Linux or `COM3` on Windows. | empty, determined by automatic detection or `--setup` |
| `profiles.<os>.defaultLayer` | Layer applied at startup and on reconnect. `<os>` is `linux`, `macos` or `windows`. | `linux`: `2`, `macos`: `0`, `windows`: `2` |

If the configuration file is missing or a profile is not present, the defaults from the table apply.

## Documentation

- [Architecture](docs/architecture.md): components, startup sequence, port detection, serial protocol and error handling.
- [Linux service runbook](docs/linux-service.md): installing, verifying, updating and removing the systemd user service.
- [Building and releasing](docs/building.md): build dependencies per platform, macOS app bundle and the release workflow.
- [Contributing](CONTRIBUTING.md): pull request process, review rules, documentation standard and policy on AI-generated contributions.

## License

This project is licensed under the Apache License 2.0. The full text is in [`LICENSE`](LICENSE).

Any distribution or derivative work must include the attribution statement from [`NOTICE`](NOTICE):

> This software includes code by Lars Faier.

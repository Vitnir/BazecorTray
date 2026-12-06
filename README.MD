# BazecorTray

BazecorTray is a system tray application for Windows, macOS and Linux that switches the active layer of a Dygma keyboard (Raise, Defy) with one click. It talks to the keyboard over its USB serial interface using the same text protocol as Dygma's configurator Bazecor, so neither Bazecor nor a keyboard shortcut is needed to change layers.

BazecorTray is an independent project. It is not affiliated with, endorsed by or supported by Dygma. Dygma, Raise, Defy and Bazecor are names of Dygma Lab S.L.; questions about BazecorTray belong in this repository's [issues](https://github.com/Vitnir/BazecorTray/issues), not with Dygma support.

## Features

- Switch between layers 0 to 9 from the tray menu.
- Apply a per-operating-system default layer at startup, for example layer 2 on Linux and layer 0 on macOS.
- Detect Dygma keyboards automatically by USB vendor ID. If the configured device path no longer exists, the keyboard is searched again at startup and on reconnect.
- Show the connection state and the keyboard firmware version in the tray menu.
- Test the connection from the command line with `--check`, which returns a usable exit code.
- Install system-wide with one installer per platform and start automatically at every login. The process does no polling and only uses CPU when a menu entry is clicked. On the reference Linux system, CPU time stayed at 40 ms after startup with about 20 MB of memory.

## Requirements

- A Dygma keyboard connected via USB.
- A desktop environment with a system tray. On Linux the tray must support the StatusNotifierItem protocol (KDE Plasma does natively; GNOME requires the AppIndicator extension) and the session must activate `graphical-session.target`, which KDE Plasma and GNOME do.
- Administrator rights for the installation. BazecorTray itself runs without elevated rights in the session of each user.
- Only to build from source: Go 1.27.4 or newer; on macOS also the Xcode Command Line Tools. See [Building and releasing](docs/building.md).

## Installation

BazecorTray is installed for all users of the computer and starts automatically at every login. The settings stay per user (see [Configuration](#configuration)).

### Fedora

On Fedora, BazecorTray is available from a package repository, so nothing has to be downloaded manually:

```bash
sudo dnf copr enable vitnir/bazecortray
sudo dnf install bazecortray
```

`dnf` verifies the signature of the package, and new versions arrive with the regular system update (`sudo dnf upgrade`). BazecorTray starts at the next login; to start it right away, run `systemctl --user start bazecortray.service`.

### Other platforms

Every [release](https://github.com/Vitnir/BazecorTray/releases/latest) contains an installer for each platform:

| Platform | File | Installation |
| --- | --- | --- |
| openSUSE and other RPM-based distributions | `BazecorTray-<version>-linux-<arch>.rpm` | Open the file, or run `sudo dnf install ./BazecorTray-<version>-linux-amd64.rpm` |
| Debian, Ubuntu and derivatives | `BazecorTray-<version>-linux-<arch>.deb` | Open the file, or run `sudo apt install ./BazecorTray-<version>-linux-amd64.deb` |
| Windows 10 and 11 (x64) | `BazecorTray-<version>-windows-amd64-setup.exe` | Open the file and follow the setup |
| macOS 12 or newer (Apple silicon and Intel) | `BazecorTray-<version>-macos-universal.pkg` | Open the file and follow the installer |

`<arch>` is `amd64` or `arm64`. `checksums.txt` in the release lists the SHA-256 checksum of every file, and every file carries a signed build provenance attestation; see [Verifying a release](SECURITY.md#verifying-a-release).

The installers are not signed with a code signing certificate. On the first start, Windows SmartScreen shows "Windows protected your PC"; select *More info* and *Run anyway*. macOS does not open the package and names it as not verified; select *Open Anyway* under *System Settings*, *Privacy & Security*, then open the package again.

What each installer sets up, how to verify the result and how to uninstall is described in [Installation and operation](docs/installation.md). Other Linux distributions can use the release archive `BazecorTray-<version>-linux-<arch>.zip`, which contains the binary and a `Makefile` for `sudo make install`.

### First start

BazecorTray detects a connected Dygma keyboard automatically and applies the default layer of the operating system profile. The first entry of the tray menu shows the firmware version once the keyboard answers, for example `v2.2.1`. To test the connection from a terminal on Linux or macOS:

```bash
bazecortray --check
```

On success the command prints the device path and firmware version, for example `✓ /dev/ttyACM0 answers: v2.2.1`, and exits with code `0`. On macOS the binary is `/Applications/BazecorTray.app/Contents/MacOS/BazecorTray`. The Windows build has no console window, so `--check` prints nothing there.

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
| Status line | Shows the connection state: `Connecting…`, the firmware version (for example `v2.2.1`), `Keyboard not reachable – retry` or `No keyboard – select a port`. Clicking it reloads the configuration file, re-detects the keyboard, reconnects and applies the selected layer again. If `defaultLayer` changed in the file, the new default layer is selected. |
| `Layer 0` to `Layer 9` | Switches the keyboard to the chosen layer. The check mark shows the layer last selected in BazecorTray. |
| `Select Port` | Lists the serial ports found at startup. Choosing one stores it in the configuration file and reconnects. |
| `Edit Configuration…` | Opens `config.json` in the editor of the desktop: on Linux the application associated with JSON files (`xdg-open`), on macOS the default text editor, on Windows Notepad. A missing file is created with the current settings first. Click the status line afterwards to apply the changes. |
| `BazecorTray <version>` | Shows the application version. Not clickable. |
| `Quit` | Exits the application. |

The tooltip of the tray icon shows the selected layer. The layer selection is not saved: after a restart, BazecorTray applies the default layer of the operating system profile again.

### Using BazecorTray and Bazecor together

BazecorTray and Bazecor can run at the same time. BazecorTray does not keep the serial port open: it opens the port only to send a single command, at startup and when a menu entry is clicked, and closes it again. Bazecor can stay connected meanwhile, and both applications keep working.

The check mark in the tray menu shows the layer last selected in BazecorTray. A layer changed with Bazecor or with a key on the keyboard does not update it.

## Configuration

BazecorTray stores its configuration in `config.json`:

| Operating system | Path |
| --- | --- |
| Windows | `%APPDATA%\BazecorTray\config.json` |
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

If the configuration file is missing or a profile is not present, the defaults from the table apply. A file that is not valid JSON is ignored, and a `defaultLayer` outside 0 to 9 is replaced by the default of its profile; BazecorTray logs both cases. The file is written atomically, so an interrupted write leaves the previous file intact.

## Bug reports and feature requests

Report problems and suggestions as [issues](https://github.com/Vitnir/BazecorTray/issues). Report security vulnerabilities privately as described in the [security policy](SECURITY.md). For bugs, include the operating system, the keyboard model, the BazecorTray version (`bazecortray --version` or the tray menu) and, on Linux, the output of `journalctl --user -u bazecortray.service -n 50`.

## Documentation

- [Architecture](docs/architecture.md): components, startup sequence, port detection, serial protocol and error handling.
- [Installation and operation](docs/installation.md): what the installers set up on each platform, verification, updates, troubleshooting and removal.
- [Building and releasing](docs/building.md): build dependencies per platform, macOS app bundle and the release workflow.
- [Security policy](SECURITY.md): reporting vulnerabilities and verifying releases.
- [Contributing](CONTRIBUTING.md): pull request process, review rules, documentation standard and policy on AI-generated contributions.

## License

This project is licensed under the Apache License 2.0. The full text is in [`LICENSE`](LICENSE).

Any distribution or derivative work must include the attribution statement from [`NOTICE`](NOTICE):

> This software includes code by Lars Faier.

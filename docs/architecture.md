# Architecture

## Overview

BazecorTray is a Go program that places an icon in the system tray and translates menu clicks into commands for a Dygma keyboard. It has no daemon component, no network interface and no persistent state besides the configuration file described in the [README](../README.MD#configuration).

The code is split into the tray integration in `main.go` and four packages under `internal/`:

| Package | Responsibility |
| --- | --- |
| `main` (`main.go`) | Command-line options, tray menu, wiring of the packages |
| `internal/config` | Location, loading, validation and atomic saving of `config.json` |
| `internal/device` | Listing serial ports and identifying Dygma keyboards by USB IDs |
| `internal/editor` | Opening `config.json` in the editor of the desktop |
| `internal/focus` | Focus protocol client: sending commands, reading and limiting replies, preparing device text for display |
| `internal/instance` | Single-instance lock per user session |

The tray user interface is provided by `fyne.io/systray`. On Linux the library registers the icon and its menu directly over D-Bus with the StatusNotifierItem and DBusMenu protocols, without GTK or other C libraries. On macOS it uses Cocoa, on Windows the notification area API. Serial ports are opened with `go.bug.st/serial` and listed with its `enumerator` package.

```mermaid
flowchart LR
    user([User]) -->|menu click| tray[System tray host]
    tray -->|"menu event<br/>D-Bus, Cocoa or Win32"| app[bazecortray]
    app -->|"version, layer.moveTo N<br/>USB serial, 115200 baud"| kbd[Dygma keyboard]
    kbd -->|reply lines, terminated by '.'| app
    app <-->|read / atomic write| cfg[(config.json)]
    app -->|log lines on stderr| log[journald / terminal]
```

## How it works

### Startup

1. `main` parses the command-line options. `--version`, `--setup` and `--check` run their task and exit without opening the tray.
2. `main` determines the configuration path with `config.Path`. If it cannot be determined, for example because neither `XDG_CONFIG_HOME` nor a home directory is available, BazecorTray runs with default settings and logs `settings are not saved: <cause>`.
3. `main` takes the single-instance lock (see [Single instance](#single-instance)). If another instance holds it, the process logs `BazecorTray is already running` and exits with code `0`.
4. `main` loads `config.json` and calls `resolvePort`. If no port is available and none is configured, `main` starts the interactive setup when standard input is a terminal; otherwise it logs `no keyboard detected, starting without port` and continues.
5. `systray.Run` starts the tray event loop and calls `onReady`.
6. `onReady` loads the configuration again, calls `resolvePort`, enumerates the serial ports once for the `Select Port` submenu and takes the default layer from the profile of the running operating system (`runtime.GOOS`, with `darwin` mapped to `macos`).
7. `onReady` builds the menu and starts `connect` in a goroutine, so the tray appears without waiting for the keyboard.

`connect` checks the connection first and applies the layer only when the keyboard answered:

```mermaid
sequenceDiagram
    participant UI as Tray menu
    participant C as connect (goroutine)
    participant K as Dygma keyboard

    C->>UI: status "Connecting…"
    C->>K: version
    alt reply received
        K-->>C: firmware version, "."
        C->>UI: status = first reply line (filtered, max. 40 characters), tooltip "BazecorTray – Layer N"
        C->>K: layer.moveTo N
        K-->>C: "."
    else open failed for 5 s, write or read error, 2 s timeout or reply too large
        C->>UI: status "Keyboard not reachable – retry"
    end
```

`connect` runs at startup, after a port is chosen in the `Select Port` submenu and after a click on the status line. Before connecting, the status line click reloads `config.json` and calls `resolvePort`; if the `defaultLayer` of the running operating system changed, the new default becomes the selected layer. A click on a layer entry sends only `layer.moveTo N`; a failure is logged but does not change the status line.

### Configuration

`config.Load` reads `config.json` and validates it:

- A missing file results in the default configuration.
- A file that is not valid JSON is ignored as a whole; BazecorTray uses the default configuration and logs the parse error.
- A profile whose `defaultLayer` is outside 0 to 9 is replaced by the default of that profile, and the error is logged. The other values of the file are kept.

`config.Save` writes the configuration into a temporary file in the same directory, flushes it to disk and renames it to `config.json`. An interrupted write therefore leaves the previous file intact. The directory is created with mode `0700` and the file with mode `0600`.

### Editing the configuration

`Edit Configuration…` creates `config.json` with the current settings if it does not exist (`config.Ensure`) and opens it with `editor.Open`: `xdg-open` on Linux, `open -t` on macOS and `notepad.exe` on Windows. The path is passed as a single program argument, never through a shell. BazecorTray does not watch the file; the changes take effect with the next click on the status line.

### Port detection

`device.IsDygma` classifies a USB serial port as a Dygma keyboard by its USB IDs only:

- vendor ID `35ef` (Dygma), any product ID,
- vendor and product ID `1209:2201` (Dygma Raise with earlier firmware).

The product name reported by the device is not used, because any USB device can report an arbitrary name.

`device.Resolve`, called by `resolvePort`, keeps the configured port if it is one of the serial ports of the system. Otherwise it selects the first Dygma keyboard, and `resolvePort` writes it to `config.json`. This handles a keyboard that reappears under a different device path, for example `/dev/ttyACM1` instead of `/dev/ttyACM0` after reconnecting. If neither is available, no port is used: a configured path that is not an available serial port never receives commands.

`resolvePort` runs only at the points listed under [Startup](#startup) and on a status line click. BazecorTray does not watch for USB hotplug events.

### Serial protocol

The keyboard firmware accepts text commands over its USB serial interface (USB CDC ACM). Dygma's firmware and Bazecor call this protocol Focus. BazecorTray uses two commands:

| Command | Purpose | Reply |
| --- | --- | --- |
| `version` | Connection test; the first reply line is shown in the status line. | Firmware version, for example `v2.2.1` |
| `layer.moveTo N` | Activates layer `N` (0 to 9). | No body |

`focus.Client.Command` implements one request:

1. Reject the command if it contains a line break, so a single call can never send more than one command.
2. Open the port at 115200 baud and set the read timeout to 100 ms.
3. Write the command followed by `\n`.
4. Read until a line consisting only of `.` arrives. Lines are accepted with `\n` or `\r\n` endings. The text before the `.` line is the reply. Each received byte is inspected once.
5. Close the port.

The request fails if no terminating `.` arrives within 2 s (`timeout waiting for reply to "<command>"`) or if the reply exceeds 4096 bytes (`response too large`). The size limit protects against faulty or malicious devices that send data without end.

Text from the keyboard is shown in the tray only after `focus.DisplayText` has kept the first line, removed control and formatting characters, including bidirectional overrides, and shortened it to 40 characters.

`Command` adds two guarantees:

- **Serialised access.** A mutex in the client ensures that only one command uses the port at a time. Concurrent clicks are processed one after another.
- **Retry on open failure.** If opening the port fails, the request is repeated every 200 ms for up to 5 s. This covers a port that another program, such as Bazecor, holds briefly. All open errors are retried, including a missing device or missing permissions, so these errors are reported only after 5 s. Write errors, read errors, timeouts and oversized replies are not retried.

Commands are not acknowledged beyond the terminating `.`. BazecorTray does not read back the active layer, so a layer change made on the keyboard itself or by another program is not reflected in the menu.

### Single instance

Only one BazecorTray runs per user session, so two processes never send commands to the same port at the same time and only one tray icon appears.

- **Linux and macOS:** `instance.Acquire` takes an exclusive `flock` on `bazecortray-<uid>.lock` in `$XDG_RUNTIME_DIR`, or in the temporary directory if that variable is not set. The file is opened without following symbolic links, and it must belong to the current user.
- **Windows:** `instance.Acquire` creates the named mutex `Local\BazecorTray-single-instance`, which is specific to the user session.

The operating system releases the lock when the process ends, also after a crash.

### Concurrency

Every menu entry has its own goroutine that waits on the entry's `ClickedCh` channel. While no entry is clicked, these goroutines are blocked and use no CPU. Shared state, the configuration (`cfg`) and the selected layer (`currentLayer`), is protected by a mutex in `onReady`. Serial requests run in separate goroutines so that the menu stays responsive while a request waits for the retry window or a timeout.

`SIGINT` and `SIGTERM` end the tray event loop via `systray.Quit`, so `Ctrl+C` in a terminal and `systemctl --user stop` exit the program cleanly.

## Error handling

| Trigger | Reaction | Observable result |
| --- | --- | --- |
| No configuration and no Dygma keyboard, started from a terminal | Interactive setup | Port list on the terminal |
| No configuration and no Dygma keyboard, started without terminal | Tray starts without port | Status `No keyboard – select a port` |
| Another instance is running | Process exits with code `0` | Log line `BazecorTray is already running` |
| `config.json` is not valid JSON, or a `defaultLayer` is outside 0 to 9 | Default values for the affected settings | Log line `invalid configuration: …; using defaults for the affected settings` |
| Configured port is not an available serial port and no Dygma keyboard is connected | No port is used | Log line `configured port <port> is not available and no Dygma keyboard was found`, status `No keyboard – select a port` |
| Port cannot be opened (missing device, no permission, held by another program) | Retry for 5 s, then give up | Status `Keyboard not reachable – retry`, log line `<port> not reachable: port busy: cannot open <port>: <cause>` |
| Keyboard does not finish its reply within 2 s | Request aborted | Status `Keyboard not reachable – retry`, log line containing `timeout waiting for reply` |
| Reply larger than 4096 bytes | Request aborted | Status `Keyboard not reachable – retry`, log line containing `response too large` |
| `layer.moveTo` fails after a layer click | Logged only | Log line `layer.moveTo N: <cause>`; the menu still shows the new layer |
| `config.json` cannot be written | Logged only; the selection is used for the current session | Log line `cannot save config: <cause>` |

The log prefix is `bazecortray: `. Logs go to standard error, which the systemd user service forwards to the journal.

## Tests

The packages under `internal/` have unit tests (`go test ./...`, `make test`). The serial protocol is tested against a simulated port, including split and oversized replies, timeouts and busy ports. `main.go` and the Windows- and macOS-specific files are excluded from the coverage measurement in SonarQube, because they need a desktop session or another operating system.

## Limitations

- The `Select Port` submenu is built once at startup. Ports that appear later are not listed until BazecorTray restarts; the status line click still finds them through `resolvePort`.
- When the keyboard is reconnected, its firmware starts on its own default layer. BazecorTray applies its layer again only after a click on the status line or a restart.
- The menu shows the layer last selected in BazecorTray, not the layer that is active on the keyboard.
- The selected layer is not persisted; only `profiles.<os>.defaultLayer` is applied at startup.

# Architecture

## Overview

BazecorTray is a single Go program (`main.go`) that places an icon in the system tray and translates menu clicks into commands for a Dygma keyboard. It has no daemon component, no network interface and no persistent state besides the configuration file described in the [README](../README.MD#configuration).

The program is built from three parts:

- **Tray user interface**, provided by `github.com/getlantern/systray`. On Linux the library uses libayatana-appindicator, which exposes the icon via the StatusNotifierItem D-Bus protocol. On macOS it uses Cocoa, on Windows the notification area API.
- **Serial client**, built on `go.bug.st/serial`. It opens the keyboard's USB serial device for each command, sends the command and closes the device again.
- **Port discovery**, built on `go.bug.st/serial/enumerator`. It lists serial ports with their USB vendor and product IDs and identifies Dygma keyboards.

```mermaid
flowchart LR
    user([User]) -->|menu click| tray[System tray host]
    tray -->|"menu event<br/>D-Bus, Cocoa or Win32"| app[bazecortray]
    app -->|"version, layer.moveTo N<br/>USB serial, 115200 baud"| kbd[Dygma keyboard]
    kbd -->|reply lines, terminated by '.'| app
    app <-->|read / write| cfg[(config.json)]
    app -->|log lines on stderr| log[journald / terminal]
```

## How it works

### Startup

1. `main` parses the command-line options. `--version`, `--setup` and `--check` run their task and exit without opening the tray.
2. `main` loads `config.json`. If the file cannot be read or `port` is empty, it calls `resolvePort`. If that finds no keyboard either, `main` starts the interactive setup when standard input is a terminal; otherwise it logs `no keyboard detected, starting without port` and continues.
3. `systray.Run` starts the tray event loop and calls `onReady`.
4. `onReady` loads the configuration again, calls `resolvePort`, enumerates the serial ports once for the `Select Port` submenu and takes the default layer from the profile of the running operating system (`runtime.GOOS`, with `darwin` mapped to `macos`).
5. `onReady` builds the menu and starts `connect` in a goroutine, so the tray appears without waiting for the keyboard.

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
        C->>UI: status = first reply line, tooltip "BazecorTray – Layer N"
        C->>K: layer.moveTo N
        K-->>C: "."
    else open failed for 5 s, write or read error, or 2 s timeout
        C->>UI: status "Keyboard not reachable – retry"
    end
```

`connect` runs at startup, after a port is chosen in the `Select Port` submenu and after a click on the status line. The status line click additionally calls `resolvePort` before connecting. A click on a layer entry sends only `layer.moveTo N`; a failure is logged but does not change the status line.

### Port detection

`isDygma` classifies a serial port as a Dygma keyboard if it is a USB device and one of the following is true:

- the USB vendor ID is `35ef` (Dygma),
- the vendor and product ID are `1209:2201` (used by the Dygma Raise),
- the USB product name contains `dygma`, `raise` or `defy` (case-insensitive).

`resolvePort` keeps the configured port if it appears in the current port list. Otherwise it selects the first port that `isDygma` accepts and writes it to `config.json`. This handles a keyboard that reappears under a different device path, for example `/dev/ttyACM1` instead of `/dev/ttyACM0` after reconnecting. If no Dygma keyboard is found, the configured value stays unchanged, even if the device no longer exists.

`resolvePort` runs only at the points listed under [Startup](#startup) and on a status line click. BazecorTray does not watch for USB hotplug events.

### Serial protocol

The keyboard firmware accepts text commands over its USB serial interface (USB CDC ACM). Dygma's firmware and Bazecor call this protocol Focus. BazecorTray uses two commands:

| Command | Purpose | Reply |
| --- | --- | --- |
| `version` | Connection test; the first reply line is shown in the status line. | Firmware version, for example `v2.2.1` |
| `layer.moveTo N` | Activates layer `N` (0 to 9). | No body |

`sendSerialCommand` implements one request:

1. Open the port at 115200 baud and set the read timeout to 100 ms.
2. Write the command followed by `\n`.
3. Read until a line consisting only of `.` arrives. Lines are accepted with `\n` or `\r\n` endings. The text before the `.` line is the reply.
4. Close the port.

If no terminating `.` arrives within 2 s, the request fails with `timeout waiting for reply to "<command>"`.

`command` wraps `sendSerialCommand` with two guarantees:

- **Serialised access.** A process-wide mutex (`serialMu`) ensures that only one command uses the port at a time. Concurrent clicks are processed one after another.
- **Retry on open failure.** If opening the port fails, the request is repeated every 200 ms for up to 5 s. This covers a port that another program, such as Bazecor, holds briefly. All open errors are retried, including a missing device or missing permissions, so these errors are reported only after 5 s. Write errors, read errors and timeouts are not retried.

Commands are not acknowledged beyond the terminating `.`. BazecorTray does not read back the active layer, so a layer change made on the keyboard itself or by another program is not reflected in the menu.

### Concurrency

Every menu entry has its own goroutine that waits on the entry's `ClickedCh` channel. While no entry is clicked, these goroutines are blocked and use no CPU. Shared state, the configuration (`cfg`) and the selected layer (`currentLayer`), is protected by a mutex in `onReady`. Serial requests run in separate goroutines so that the menu stays responsive while a request waits for the retry window or a timeout.

`SIGINT` and `SIGTERM` end the tray event loop via `systray.Quit`, so `Ctrl+C` in a terminal and `systemctl --user stop` exit the program cleanly.

## Error handling

| Trigger | Reaction | Observable result |
| --- | --- | --- |
| No configuration and no Dygma keyboard, started from a terminal | Interactive setup | Port list on the terminal |
| No configuration and no Dygma keyboard, started without terminal | Tray starts without port | Status `No keyboard – select a port` |
| Port cannot be opened (missing device, no permission, held by another program) | Retry for 5 s, then give up | Status `Keyboard not reachable – retry`, log line `<port> not reachable: port busy: cannot open <port>: <cause>` |
| Keyboard does not finish its reply within 2 s | Request aborted | Status `Keyboard not reachable – retry`, log line containing `timeout waiting for reply` |
| `layer.moveTo` fails after a layer click | Logged only | Log line `layer.moveTo N: <cause>`; the menu still shows the new layer |
| `config.json` cannot be written during automatic detection | Logged only; the detected port is used for the current session | Log line `cannot save config: <cause>` |

The log prefix is `bazecortray: `. Logs go to standard error, which the systemd user service forwards to the journal.

## Limitations

- The `Select Port` submenu is built once at startup. Ports that appear later are not listed until BazecorTray restarts; the status line click still finds them through `resolvePort`.
- When the keyboard is reconnected, its firmware starts on its own default layer. BazecorTray applies its layer again only after a click on the status line or a restart.
- The menu shows the layer last selected in BazecorTray, not the layer that is active on the keyboard.
- The selected layer is not persisted; only `profiles.<os>.defaultLayer` is applied at startup.

# Linux service runbook

This runbook installs BazecorTray as a systemd user service so that it starts with the graphical session and restarts after a crash. It also covers verification, updates, troubleshooting and removal.

## Prerequisites

- A desktop session managed by systemd that activates `graphical-session.target`. KDE Plasma and GNOME do this by default. Check with:

  ```bash
  systemctl --user is-active graphical-session.target
  ```

  The expected output is `active`. If it is not, use the [XDG autostart alternative](#alternative-xdg-autostart).
- A tray that supports StatusNotifierItem. GNOME requires the AppIndicator and KStatusNotifierItem Support extension.
- Access to the keyboard's serial device. Check the group of the device and your memberships:

  ```bash
  ls -l /dev/serial/by-id/
  ls -l /dev/ttyACM0
  id -nG
  ```

  If the device belongs to `dialout` (Fedora, Debian, Ubuntu) or `uucp` (Arch Linux) and you are not a member, add yourself with `sudo usermod -aG dialout "$USER"` and log in again.
- The `bazecortray` binary and `bazecortray.service`, both contained in the Linux archive of a [release](https://github.com/Vitnir/BazecorTray/releases/latest). When building from source, see [Building and releasing](building.md); the unit file is in `packaging/linux/`.

## Installation

1. Confirm that the binary reaches the keyboard:

   ```bash
   ./bazecortray --check
   ```

2. Install the binary and the unit file. The unit file expects the binary at `~/.local/bin/bazecortray`. The commands below use the paths of a source checkout; from an extracted release archive, use `bazecortray.service` instead of `packaging/linux/bazecortray.service`.

   ```bash
   install -Dm755 bazecortray ~/.local/bin/bazecortray
   install -Dm644 packaging/linux/bazecortray.service ~/.config/systemd/user/bazecortray.service
   ```

3. Enable and start the service:

   ```bash
   systemctl --user daemon-reload
   systemctl --user enable --now bazecortray.service
   ```

   `enable` links the service into `graphical-session.target.wants`, so it starts with every graphical login.

## Verification

1. Check the service state:

   ```bash
   systemctl --user status bazecortray.service
   ```

   Success: `Active: active (running)`.

2. Check the log:

   ```bash
   journalctl --user -u bazecortray.service -n 20
   ```

   Success: a line in the form `bazecortray: connected to /dev/ttyACM0 (v2.2.1)`. Device path and version depend on your system.

3. Open the tray menu. The status line shows the firmware version and the default layer has a check mark.

## Service definition

The unit file is stored in `packaging/linux/bazecortray.service`.

| Setting | Value | Effect |
| --- | --- | --- |
| `PartOf`, `After`, `Requisite`, `WantedBy` | `graphical-session.target` | Starts with the graphical session and stops when it ends. Starting it outside a graphical session fails instead of creating a tray icon without a display. |
| `Restart`, `RestartSec` | `on-failure`, `5` | A crash or non-zero exit is followed by a restart after 5 s. Quitting from the tray menu exits with code `0` and is not restarted. |
| `Nice`, `CPUWeight` | `10`, `20` | Lower scheduling priority than interactive applications. |
| `MemoryMax` | `64M` | Upper memory limit. Measured usage on the reference system was about 20 MB. |

## Update

```bash
go build -trimpath -ldflags="-s -w" -o bazecortray .
install -Dm755 bazecortray ~/.local/bin/bazecortray
systemctl --user restart bazecortray.service
```

If `packaging/linux/bazecortray.service` changed, install it again as in installation step 2 and run `systemctl --user daemon-reload` before the restart.

Verify as described in [Verification](#verification).

## Troubleshooting

| Symptom | Likely cause | Action |
| --- | --- | --- |
| Status line shows `Keyboard not reachable – retry` | Device missing, no permission, or another program holds the port | Read the cause in `journalctl --user -u bazecortray.service`. `Permission denied` means missing group membership (see [Prerequisites](#prerequisites)). Close Bazecor if it is running, then click the status line. |
| Status line shows `No keyboard – select a port` | No port configured and no Dygma keyboard detected at startup | Connect the keyboard and click the status line, or choose the port under `Select Port`. |
| Keyboard is on the wrong layer after reconnecting it | The firmware starts on its own default layer; BazecorTray does not watch for hotplug events | Click the status line. |
| `systemctl --user start` reports a failed dependency and the service stays `inactive` | Started outside a graphical session, for example over SSH | Start it from within the desktop session, or let the next graphical login start it. |
| Service runs, but no tray icon appears | The desktop has no StatusNotifierItem host | On GNOME, install and enable the AppIndicator extension. |
| `bazecortray --check` prints `timeout waiting for reply to "version"` | The device does not answer the Focus protocol, for example because a different serial device is configured | Run `bazecortray --setup` and pick the port marked `← Dygma`. |

## Alternative: XDG autostart

Desktop sessions without `graphical-session.target` can start BazecorTray through the XDG autostart directory instead. There is no automatic restart in this mode, and logs are written to the session log instead of a dedicated journal unit.

```ini
# ~/.config/autostart/bazecortray.desktop
[Desktop Entry]
Type=Application
Name=BazecorTray
Exec=/home/<user>/.local/bin/bazecortray
X-GNOME-Autostart-enabled=true
```

Replace `<user>` with your user name. Do not use the systemd service and the autostart entry at the same time, otherwise two tray icons appear.

## Removal

```bash
systemctl --user disable --now bazecortray.service
rm ~/.config/systemd/user/bazecortray.service ~/.local/bin/bazecortray
systemctl --user daemon-reload
```

The configuration in `~/.config/bazecortray/` is kept. Delete the directory to remove it as well.

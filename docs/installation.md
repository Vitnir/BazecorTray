# Installation and operation

This runbook describes what the BazecorTray installers set up on each platform, how to verify an installation, how to update and remove it, and how to diagnose common problems.

All installers follow the same model: the files are installed system-wide with administrator rights, and BazecorTray runs without elevated rights in the desktop session of every user who logs in. A tray application needs a user session; it cannot run as a system service. The configuration file stays per user (see the [README](../README.MD#configuration)).

## Linux

### Fedora repository

On Fedora, install BazecorTray from the COPR repository `vitnir/bazecortray`:

```bash
sudo dnf copr enable vitnir/bazecortray
sudo dnf install bazecortray
```

COPR signs the packages with the repository key, which `dnf copr enable` imports, and `dnf` verifies every package against it. New releases arrive with the regular system update (`sudo dnf upgrade`). The repository package is built from the same Linux release archive as the `.rpm` attached to the GitHub release.

### Installed files

The packages and `sudo make install` install the same files. They differ only in the prefix:

| File | Package | `sudo make install` | Purpose |
| --- | --- | --- | --- |
| Binary | `/usr/bin/bazecortray` | `/usr/local/bin/bazecortray` | Tray application |
| systemd user unit | `/usr/lib/systemd/user/bazecortray.service` | `/usr/local/lib/systemd/user/bazecortray.service` | Starts BazecorTray in every graphical session |
| udev rule | `/usr/lib/udev/rules.d/70-bazecortray.rules` | `/etc/udev/rules.d/70-bazecortray.rules` | Grants the logged-in user access to Dygma keyboards |
| Manual page | `/usr/share/man/man1/bazecortray.1` | `/usr/local/share/man/man1/bazecortray.1` | `man bazecortray` |
| Desktop entry | `/usr/share/applications/de.faier.bazecortray.desktop` | `/usr/local/share/applications/de.faier.bazecortray.desktop` | Application menu entry to start BazecorTray manually |
| Icons | `/usr/share/icons/hicolor/<size>/apps/bazecortray.png` | `/usr/local/share/icons/hicolor/<size>/apps/bazecortray.png` | Icon in the sizes 48, 128, 256 and 512 pixels |
| AppStream metadata | `/usr/share/metainfo/de.faier.bazecortray.metainfo.xml` | `/usr/local/share/metainfo/de.faier.bazecortray.metainfo.xml` | Description, license and links shown by KDE Discover and GNOME Software |

The udev rule must be installed under `/etc` with `make install`, because udev does not read rules from `/usr/local`.

After installing the files, the package scripts and `make install`:

1. reload the udev rules and apply them to connected serial devices (`udevadm control --reload`, `udevadm trigger --subsystem-match=tty --action=change`),
2. enable the user unit for all users (`systemctl --global enable bazecortray.service`).

The unit starts with `graphical-session.target` at the next login of each user. To start it in the current session without logging out, run as your user:

```bash
systemctl --user daemon-reload
systemctl --user start bazecortray.service
```

### Access to the keyboard

The udev rule `70-bazecortray.rules` tags the serial device of Dygma keyboards (USB vendor ID `35ef`, and `1209:2201` for the Raise with earlier firmware) with `uaccess`. systemd-logind then grants read and write access to the user who is logged in at the local seat. Membership in the `dialout` or `uucp` group is not required. Users connected only remotely, for example over SSH, do not get access through this rule.

### Service definition

| Setting | Value | Effect |
| --- | --- | --- |
| `PartOf`, `After`, `Requisite`, `WantedBy` | `graphical-session.target` | Starts with the graphical session and stops when it ends. Starting it outside a graphical session fails instead of creating a tray icon without a display. |
| `Restart`, `RestartSec` | `on-failure`, `5` | A crash or non-zero exit is followed by a restart after 5 s. Quitting from the tray menu exits with code `0` and is not restarted. |
| `Nice`, `CPUWeight` | `10`, `20` | Lower scheduling priority than interactive applications. |
| `MemoryMax` | `64M` | Upper memory limit. Measured usage on the reference system was about 20 MB. |

### Install from the release archive or the source tree

For distributions without `.rpm` or `.deb` support, the Linux archive `BazecorTray-<version>-linux-<arch>.zip` contains the binary, the files from the table above and the `Makefile`:

```bash
unzip BazecorTray-1.2.0-linux-amd64.zip
cd BazecorTray-1.2.0-linux-amd64
sudo make install
```

In the source tree, build first as a regular user, because `make install` does not build:

```bash
make
sudo make install
```

The Linux binary is statically linked and needs no additional libraries.

### Verification

1. Check that the unit is enabled for all users:

   ```bash
   systemctl --global is-enabled bazecortray.service
   ```

   Expected output: `enabled`.

2. After logging in again, check the service of your session:

   ```bash
   systemctl --user status bazecortray.service
   journalctl --user -u bazecortray.service -n 20
   ```

   Success: `Active: active (running)` and a log line in the form `bazecortray: connected to /dev/ttyACM0 (v2.2.1)`. Device path and version depend on your system.

3. Check the access rule on the device:

   ```bash
   udevadm info -q property /dev/ttyACM0 | grep TAGS
   getfacl /dev/ttyACM0
   ```

   Success: `TAGS` contains `uaccess`, and `getfacl` lists your user with `rw-`.

### Update

With the COPR repository, `sudo dnf upgrade` installs new releases. Otherwise, install the newer package over the existing one, for example with `sudo dnf install ./BazecorTray-<version>-linux-amd64.rpm`. The service stays enabled. A running instance keeps the old binary until it is restarted:

```bash
systemctl --user restart bazecortray.service
```

With `make install`, repeat `sudo make install` with the new archive or source tree, then restart the service as above.

### Removal

| Installed with | Command |
| --- | --- |
| `.rpm` | `sudo dnf remove bazecortray` |
| `.deb` | `sudo apt remove bazecortray` |
| `make install` | `sudo make uninstall` in the archive or source directory |

Removal disables the unit for all users. A running instance keeps running until logout or `systemctl --user stop bazecortray.service`. The configuration in `~/.config/bazecortray/` is kept; delete the directory to remove it as well.

### Troubleshooting

| Symptom | Likely cause | Action |
| --- | --- | --- |
| Status line shows `Keyboard not reachable – retry` | Device missing, no access, or another program holds the port | Read the cause in `journalctl --user -u bazecortray.service`. For `Permission denied`, check the udev rule as described in [Verification](#verification) step 3. Close Bazecor if it is running, then click the status line. |
| Status line shows `No keyboard – select a port` | No port configured and no Dygma keyboard detected at startup | Connect the keyboard and click the status line, or choose the port under `Select Port`. |
| Keyboard is on the wrong layer after reconnecting it | The firmware starts on its own default layer; BazecorTray does not watch for hotplug events | Click the status line. |
| `systemctl --user start` reports a failed dependency | Started outside a graphical session, for example over SSH | Start it from within the desktop session, or log in again. |
| Service runs, but no tray icon appears | The desktop has no StatusNotifierItem host | On GNOME, install and enable the AppIndicator extension. |
| `bazecortray --check` prints `timeout waiting for reply to "version"` | The configured device does not answer the Focus protocol | Run `bazecortray --setup` and pick the port marked `← Dygma`. |

### Migration from a per-user installation

Earlier versions of this runbook installed BazecorTray per user to `~/.local/bin/bazecortray` and `~/.config/systemd/user/bazecortray.service`. A unit in `~/.config/systemd/user` takes precedence over the system-wide unit. Remove the per-user installation before or after installing system-wide:

```bash
systemctl --user disable --now bazecortray.service
rm ~/.config/systemd/user/bazecortray.service ~/.local/bin/bazecortray
systemctl --user daemon-reload
systemctl --user start bazecortray.service
```

## Windows

The setup program `BazecorTray-<version>-windows-amd64-setup.exe` is built with Inno Setup from `packaging/windows/BazecorTray.iss`. It requires administrator rights and sets up:

| Item | Location |
| --- | --- |
| Program files | `C:\Program Files\BazecorTray\` (`BazecorTray.exe`, `LICENSE`, `NOTICE`, `README.md`) |
| Start menu entry | *All apps*, `BazecorTray` |
| Autostart for all users | Registry value `BazecorTray` under `HKEY_LOCAL_MACHINE\Software\Microsoft\Windows\CurrentVersion\Run` |
| Uninstaller | *Settings*, *Apps*, *Installed apps*, `BazecorTray`, publisher `Lars Faier` |

At the end of the setup, *Start BazecorTray now* starts the application for the user who ran the setup. Other users get it at their next sign-in.

`BazecorTray.exe` and the setup program carry version information: *Properties*, *Details* shows product name, version, company `Lars Faier` and copyright.

The setup program is not signed. SmartScreen shows "Windows protected your PC" with publisher *Unknown* on the first start, because Windows reads the publisher only from a code signature; select *More info* and *Run anyway*.

**Update:** Run the setup program of the newer version. It closes a running instance, replaces the files and keeps the autostart entry.

**Removal:** Uninstall BazecorTray under *Settings*, *Apps*, *Installed apps*. The uninstaller removes the program files, the start menu entry and the autostart entry. The configuration in `%APPDATA%\BazecorTray\` of each user is kept.

**Verification:** After sign-in, the BazecorTray icon appears in the notification area. If it is hidden, it is listed under the arrow next to the clock. The value `BazecorTray` must exist under the Run key listed above.

## macOS

The installer package `BazecorTray-<version>-macos-universal.pkg` contains a universal application for Apple silicon and Intel. It requires administrator rights and sets up:

| Item | Location |
| --- | --- |
| Application | `/Applications/BazecorTray.app` |
| LaunchAgent for all users | `/Library/LaunchAgents/de.faier.bazecortray.plist` |
| Uninstall script | `/Applications/BazecorTray.app/Contents/Resources/uninstall.sh` |

The LaunchAgent starts BazecorTray in the session of every user at login and restarts it after a crash, but not after *Quit*. After the installation, the package starts BazecorTray for the user who is logged in at the console. BazecorTray appears only in the menu bar, not in the Dock.

The installer shows a welcome page, the installation and a conclusion page with the uninstall command.

The package is not signed. macOS does not open it and names it as not verified. Select *Open Anyway* under *System Settings*, *Privacy & Security*, confirm with the administrator password, and open the package again.

**Update:** Open the package of the newer version. It stops the running instance of the logged-in user, replaces the application and starts it again.

**Removal:**

```bash
sudo /Applications/BazecorTray.app/Contents/Resources/uninstall.sh
```

The script stops BazecorTray for the logged-in user, removes the LaunchAgent and the application and removes the package receipt. Instances of other users that are logged in at the same time keep running until they log out. The configuration in `~/.config/bazecortray/` of each user is kept.

**Verification:**

```bash
launchctl print "gui/$(id -u)/de.faier.bazecortray" | grep state
```

Expected output: `state = running`.

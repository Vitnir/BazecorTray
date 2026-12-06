# Building and releasing

This document describes how to build BazecorTray on each platform and how the GitHub release workflow produces the published binaries.

## Overview

BazecorTray is a single Go module (`go.mod`, module `BazecorTray`, `go 1.27.4`). The icons `icon.png` and `icon.ico` are embedded into the binary with `go:embed`, so the binary has no runtime file dependencies. The Windows build additionally links `icon.syso`, which gives the `.exe` its file icon in Explorer.

Whether cgo is required depends on the platform:

| Platform | cgo | Reason |
| --- | --- | --- |
| Linux | required | `getlantern/systray` links GTK 3 and libayatana-appindicator through `pkg-config`. |
| macOS | required | `getlantern/systray` uses Cocoa; the port enumerator of `go.bug.st/serial` uses IOKit. |
| Windows | not required | Both libraries use the Win32 API directly. |

## Version number

The version shown by `--version` and in the tray menu is the variable `appVersion` in `main.go`. It can be set at build time:

```bash
go build -ldflags "-X main.appVersion=1.2.0" -o bazecortray .
```

Without this flag the value from `main.go` is used.

## Linux

Install the build dependencies:

```bash
# Fedora
sudo dnf install golang gcc pkgconf-pkg-config gtk3-devel libayatana-appindicator-gtk3-devel

# Debian, Ubuntu
sudo apt-get install golang gcc pkg-config libgtk-3-dev libayatana-appindicator3-dev
```

Build:

```bash
go build -trimpath -ldflags="-s -w" -o bazecortray .
```

`-s -w` removes the symbol table and debug information and reduces the binary size. The compiler emits a deprecation warning for `app_indicator_new` from libayatana-appindicator; the warning does not affect the build.

Distributions that only ship the older libappindicator3 can build with the `legacy_appindicator` tag, which makes `getlantern/systray` link `appindicator3-0.1` instead:

```bash
go build -tags legacy_appindicator -o bazecortray .
```

For installation as a background service, continue with the [Linux service runbook](linux-service.md).

## Windows

```powershell
go install github.com/akavel/rsrc@latest
rsrc -ico icon.ico -o icon.syso
go build -ldflags="-H windowsgui" -o BazecorTray.exe
```

`-H windowsgui` builds a GUI subsystem binary, so no console window opens. As a consequence, `--check` and `--setup` print nothing when run from this binary. Use a build without `-H windowsgui` for these options.

`icon.syso` is checked into the repository. Regenerate it only after changing `icon.ico`, for example with ImageMagick:

```powershell
magick icon.png -define icon:auto-resize=64,48,32,16 icon.ico
```

## macOS

Build natively on a Mac with Xcode Command Line Tools installed:

```bash
go build -o BazecorTray .
```

To get a Dock-less menu bar application with its own icon, wrap the binary in an app bundle. The following procedure is not exercised by the release workflow.

1. Create `BazecorTray.icns` from `icon.png`:

   ```bash
   mkdir BazecorTray.iconset
   for size in 16 32 128 256 512; do
     sips -z $size $size icon.png --out BazecorTray.iconset/icon_${size}x${size}.png
     sips -z $((size * 2)) $((size * 2)) icon.png --out BazecorTray.iconset/icon_${size}x${size}@2x.png
   done
   iconutil -c icns BazecorTray.iconset
   ```

2. Create the bundle structure and copy the binary and the icon:

   ```text
   BazecorTray.app/
     Contents/
       Info.plist
       MacOS/BazecorTray
       Resources/BazecorTray.icns
   ```

3. Create `Contents/Info.plist`. `LSUIElement` hides the Dock icon while keeping the menu bar item.

   ```xml
   <?xml version="1.0" encoding="UTF-8"?>
   <!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
   <plist version="1.0">
   <dict>
     <key>CFBundleName</key>
     <string>BazecorTray</string>
     <key>CFBundleExecutable</key>
     <string>BazecorTray</string>
     <key>CFBundleIconFile</key>
     <string>BazecorTray</string>
     <key>CFBundleIdentifier</key>
     <string>de.faier.bazecortray</string>
     <key>CFBundleVersion</key>
     <string>1.1.0</string>
     <key>LSUIElement</key>
     <true/>
   </dict>
   </plist>
   ```

4. Optionally build a universal binary for Intel and Apple silicon:

   ```bash
   GOARCH=amd64 CGO_ENABLED=1 go build -o build/BazecorTray-amd64 .
   GOARCH=arm64 CGO_ENABLED=1 go build -o build/BazecorTray-arm64 .
   lipo -create build/BazecorTray-amd64 build/BazecorTray-arm64 -output BazecorTray.app/Contents/MacOS/BazecorTray
   ```

To start the application at login, add `BazecorTray.app` under System Settings, General, Login Items.

## Release workflow

`.github/workflows/release.yml` runs when a tag matching `v*.*.*` is pushed. It builds on GitHub-hosted runners and attaches one ZIP archive per target to the GitHub release of that tag:

| Job | Runner | Output |
| --- | --- | --- |
| `build-linux` | `ubuntu-latest` | `BazecorTray-linux-amd64.zip` |
| `build-macos` | `macos-latest`, matrix `amd64` and `arm64` | `BazecorTray-darwin-amd64.zip`, `BazecorTray-darwin-arm64.zip` |
| `build-windows` | `windows-latest` | `BazecorTray-windows-amd64.zip` |

The Go version is read from `go.mod` (`go-version-file: go.mod`), so `go.mod` is the only place where the required Go version is maintained. The macOS job sets `CGO_ENABLED: '1'` because Go disables cgo by default when cross-compiling, and the `amd64` build runs on an Apple silicon runner.

The archives contain the plain binary. The workflow does not create a macOS app bundle and does not set `appVersion` from the tag.

## GoReleaser configuration

`.goreleaser.yml` is not used by the release workflow. It describes a single-host build of Windows, macOS and Linux for `amd64` and `arm64`. In its current form it cannot produce working Linux and macOS binaries:

- Linux and macOS builds need cgo (see [Overview](#overview)). Go disables cgo when cross-compiling unless a C cross-compiler for the target is configured, and the file configures none.
- The linker flag `-H windowsgui` is set for all targets, but it is only valid for Windows.
- The top-level key `archive` uses the syntax of GoReleaser v1. GoReleaser v2 expects `archives`.

Use the release workflow for releases until the configuration has been adapted.

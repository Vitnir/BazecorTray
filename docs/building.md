# Building and releasing

This document describes how to build BazecorTray on each platform and how the GitHub release workflow produces the published binaries.

## Overview

BazecorTray is a single Go module (`go.mod`, module `BazecorTray`, `go 1.27.4`). The icons `icon.png` and `icon.ico` are embedded into the binary with `go:embed`, so the binary has no runtime file dependencies. The Windows build additionally links `icon_windows_amd64.syso`, which gives the `.exe` its file icon in Explorer. The `_windows_amd64` suffix restricts the file to that target; without it, Go passes the Windows object file to the linker on every platform, and the macOS and Linux `arm64` linkers reject it.

Whether cgo is required depends on the platform:

| Platform | cgo | Reason |
| --- | --- | --- |
| Linux | required | `getlantern/systray` links GTK 3 and libayatana-appindicator through `pkg-config`. |
| macOS | required | `getlantern/systray` uses Cocoa; the port enumerator of `go.bug.st/serial` uses IOKit. |
| Windows | not required | Both libraries use the Win32 API directly. |

## Version number

The version shown by `--version` and in the tray menu is the variable `appVersion` in `main.go`. The build workflow sets it with a linker flag:

```bash
go build -ldflags "-X main.appVersion=1.2.0" -o bazecortray .
```

Builds without this flag report `dev`.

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
rsrc -arch amd64 -ico icon.ico -o icon_windows_amd64.syso
go build -ldflags="-H windowsgui" -o BazecorTray.exe
```

`-H windowsgui` builds a GUI subsystem binary, so no console window opens. As a consequence, `--check` and `--setup` print nothing when run from this binary. Use a build without `-H windowsgui` for these options.

`icon_windows_amd64.syso` is checked into the repository. Regenerate it only after changing `icon.ico`, for example with ImageMagick:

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

Releases are built and published by GitHub Actions without manual steps. Four workflows in `.github/workflows/` share the work:

| Workflow | Trigger | Task |
| --- | --- | --- |
| `build.yml` | Called by the other two workflows | Builds all targets and uploads one ZIP archive per target as a workflow artifact |
| `ci.yml` | Pull request to `main` | Checks branch name and commit messages, runs `gofmt` and `go vet`, runs the tests with coverage, builds all targets with version `0.0.0-pr.<number>` |
| `sonarqube.yml` | Completion of `ci.yml` for a pull request | Analyzes the pull request with SonarQube Cloud, see [Code analysis](#code-analysis) |
| `release.yml` | Push to `main`, that is, every merged pull request | Determines the version, builds all targets, analyzes `main` with SonarQube Cloud and publishes a release if required |

```mermaid
flowchart LR
    pr[Pull request] -->|ci.yml| checks{Conventions, Lint,<br/>Test, Build}
    checks -->|all passed, approved| merge[Merge to main]
    merge -->|release.yml| version[scripts/next-version.sh]
    version --> build[build.yml]
    build -->|"release=true"| publish["Tag vX.Y.Z and<br/>GitHub release"]
    build -->|"release=false"| artifacts[Artifacts only]
```

### Version calculation

`scripts/next-version.sh` reads the commits since the latest tag matching `vMAJOR.MINOR.PATCH` and applies the rules from [`CONTRIBUTING.md`](../CONTRIBUTING.md#commit-messages):

| Commits since the last release contain | Result, starting from `v1.4.2` |
| --- | --- |
| a breaking change (`<type>!:` or `BREAKING CHANGE:` footer) | `2.0.0` |
| `feat`, but no breaking change | `1.5.0` |
| only `fix` or `perf` besides types without release | `1.4.3` |
| no `fix`, `perf`, `feat` or breaking change | no release; build version `1.4.2+<commit>` |

Commits whose subject does not follow Conventional Commits are ignored. This applies to the commits before the automation was introduced.

The script can be run locally to preview the next release:

```bash
scripts/next-version.sh          # release=..., version=..., previous=...
scripts/next-version.sh --notes  # release notes in Markdown
```

### Release contents

Each release contains one archive per target and a `checksums.txt` with the SHA-256 checksums of all archives. The release notes list breaking changes, features and fixes with their commit hashes.

| Target | Runner | Archive | Binary |
| --- | --- | --- | --- |
| `linux-amd64` | `ubuntu-latest` | `BazecorTray-<version>-linux-amd64.zip` | `bazecortray` |
| `linux-arm64` | `ubuntu-24.04-arm` | `BazecorTray-<version>-linux-arm64.zip` | `bazecortray` |
| `darwin-arm64` | `macos-latest` | `BazecorTray-<version>-darwin-arm64.zip` | `BazecorTray` |
| `darwin-amd64` | `macos-latest` (cross-compiled) | `BazecorTray-<version>-darwin-amd64.zip` | `BazecorTray` |
| `windows-amd64` | `windows-latest` | `BazecorTray-<version>-windows-amd64.zip` | `BazecorTray.exe` |

Every archive also contains `LICENSE`, `NOTICE` and `README.MD`, as required by the Apache License 2.0 for redistribution. The Linux archives additionally contain `bazecortray.service` for the [Linux service](linux-service.md).

The Go version is read from `go.mod` (`go-version-file: go.mod`), so `go.mod` is the only place where it is maintained. `CGO_ENABLED` is set explicitly per target, because Go disables cgo when cross-compiling, which applies to `darwin-amd64` on the Apple silicon runner. The workflow does not create a macOS app bundle.

### Code analysis

SonarQube Cloud (organization `vitnir`, project `Vitnir_BazecorTray`) analyzes every pull request and `main`. It applies the quality gate `Sonar way`, which requires at least 80 % test coverage, at most 3 % duplicated lines and an A rating for security, reliability and maintainability on new code, and all security hotspots to be reviewed.

The analysis of a pull request is split into two workflows, so that pull requests from forks are analyzed the same way as pull requests from branches of this repository:

1. `ci.yml` runs the tests of the pull request without access to any credentials and uploads the coverage report and the pull request data as the artifact `sonar-input`.
2. `sonarqube.yml` starts when `ci.yml` has finished successfully. It runs in the context of this repository, validates the pull request data, checks out the pull request sources and passes them with the coverage report to the SonarQube scanner. It never builds or executes code from the pull request. SonarQube Cloud reports the result of the quality gate as a check on the pull request.

The analysis configuration (`-Dsonar.*` arguments) is defined in the workflows on `main`. A `sonar-project.properties` file in a pull request is deleted before the analysis, so a pull request cannot change which files are measured.

The workflows authenticate with secretless analysis: the SonarQube Auth action exchanges the GitHub OIDC token of the job for a project-scoped token that is valid for 30 minutes. No SonarQube token is stored in the repository. Secretless analysis is enabled in the SonarQube Cloud organization settings under *Analysis*.

`release.yml` analyzes `main` with the released version as project version (`sonar.projectVersion`). Because the project uses the new code definition *Previous version*, the period that counts as new code starts again with every release.

Open question: SonarQube documents secretless analysis only for workflows triggered by `pull_request` and `push`. Whether GitHub issues the OIDC token to a `workflow_run` workflow is not documented. The first pull request after `sonarqube.yml` reaches `main` verifies this. If the authentication step fails, `sonarqube.yml` has to use a stored `SONAR_TOKEN` secret instead.

### Constraints

- The tag is created by `gh release create` in the same workflow run. Tags created with the workflow token do not trigger other workflows, which is why build and release run in one workflow.
- `release.yml` runs with `concurrency: release`. Two merges in quick succession are processed one after the other, so both runs cannot compute the same version.
- If a build target fails, no release is published. The merge stays on `main`, and the next releasable merge includes its changes.

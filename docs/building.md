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

`make` runs the same build with the version derived from the latest tag (`git describe`). `make test`, `make lint` and `make check` run the tests, the formatting and vet checks, and the connection test. For the system-wide installation with `sudo make install`, see [Installation and operation](installation.md#linux).

## Windows

```powershell
go build -ldflags="-H windowsgui" -o BazecorTray.exe
```

`-H windowsgui` builds a GUI subsystem binary, so no console window opens. As a consequence, `--check` and `--setup` print nothing when run from this binary. Use a build without `-H windowsgui` for these options.

`icon_windows_amd64.syso` is checked into the repository and gives the executable its icon. Regenerate it only after changing the icon:

```powershell
magick icon.png -define icon:auto-resize=64,48,32,16 icon.ico
go install github.com/akavel/rsrc@latest
rsrc -arch amd64 -ico icon.ico -o icon_windows_amd64.syso
```

The setup program is built with [Inno Setup](https://jrsoftware.org/isinfo.php) 6 from `packaging/windows/BazecorTray.iss`:

```powershell
iscc /DAppVersion=1.2.0 /DSourceDir=<directory with BazecorTray.exe, LICENSE, NOTICE, README.MD, icon.ico> /DOutputDir=dist packaging\windows\BazecorTray.iss
```

## macOS

Build natively on a Mac with Xcode Command Line Tools installed:

```bash
go build -o BazecorTray .
```

The application bundle `BazecorTray.app` and the installer package are created by the job `darwin-pkg` in `build.yml` (see [Release contents](#release-contents)). It combines the `arm64` and `amd64` binaries with `lipo` into a universal binary, generates `Info.plist` from `packaging/macos/Info.plist.in` and the icon set from `icon.png`, and packages the bundle with the LaunchAgent `packaging/macos/de.faier.bazecortray.plist` and the scripts in `packaging/macos/scripts/` with `pkgbuild`. `Info.plist` sets `LSUIElement`, so the application has no Dock icon.

## Release workflow

Releases are built and published by GitHub Actions without manual steps. Three workflows in `.github/workflows/` share the work:

| Workflow | Trigger | Task |
| --- | --- | --- |
| `build.yml` | Called by the other two workflows | Builds all targets and uploads one ZIP archive per target as a workflow artifact |
| `ci.yml` | Pull request to `main` | Checks branch name and commit messages, runs `gofmt` and `go vet`, runs the tests with coverage, analyzes the pull request with SonarQube Cloud (see [Code analysis](#code-analysis)) and builds all targets with version `0.0.0-pr.<number>` |
| `release.yml` | Push to `main`, that is, every merged pull request | Determines the version, builds all targets, analyzes `main` with SonarQube Cloud and publishes a release if required |

```mermaid
flowchart LR
    pr[Pull request] -->|ci.yml| checks{Conventions, Lint, Test,<br/>SonarQube, Build}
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

Each release contains the following files. `checksums.txt` lists the SHA-256 checksum of every file.

| File | Built by | Content |
| --- | --- | --- |
| `BazecorTray-<version>-linux-amd64.zip`, `…-linux-arm64.zip` | `ubuntu-latest`, `ubuntu-24.04-arm` | Binary `bazecortray`, `Makefile`, systemd unit template, udev rule, desktop entry, icon |
| `BazecorTray-<version>-linux-amd64.rpm`, `.deb`, and the same for `arm64` | same jobs, with [nfpm](https://nfpm.goreleaser.com/) and `packaging/linux/nfpm.yaml` | System-wide installation under `/usr`, see [Installation and operation](installation.md#linux) |
| `BazecorTray-<version>-darwin-arm64.zip`, `…-darwin-amd64.zip` | `macos-latest` (`darwin-amd64` cross-compiled) | Binary `BazecorTray` |
| `BazecorTray-<version>-macos-universal.pkg` | job `darwin-pkg` on `macos-latest` | Universal application bundle (`lipo` of both macOS binaries) and LaunchAgent, built with `pkgbuild` from `packaging/macos/` |
| `BazecorTray-<version>-windows-amd64.zip` | `windows-latest` | Binary `BazecorTray.exe` |
| `BazecorTray-<version>-windows-amd64-setup.exe` | same job, with Inno Setup and `packaging/windows/BazecorTray.iss` | Setup program for all users |

The version of nfpm is pinned with checksums in `tools/go.mod` and `tools/go.sum`, a separate module that does not affect the dependencies of BazecorTray. Inno Setup 6 is preinstalled on the GitHub-hosted Windows runners.

Every archive and package also contains `LICENSE` and `NOTICE`, as required by the Apache License 2.0 for redistribution. Installers are not code-signed; see [Installation and operation](installation.md) for the resulting warnings.

The Go version is read from `go.mod` (`go-version-file: go.mod`), so `go.mod` is the only place where it is maintained. `CGO_ENABLED` is set explicitly per target, because Go disables cgo when cross-compiling, which applies to `darwin-amd64` on the Apple silicon runner. The workflow does not create a macOS app bundle.

### Code analysis

SonarQube Cloud (organization `vitnir`, project `Vitnir_BazecorTray`) analyzes every pull request and `main`. It applies the quality gate `Sonar way`, which requires at least 80 % test coverage, at most 3 % duplicated lines and an A rating for security, reliability and maintainability on new code, and all security hotspots to be reviewed.

The job `SonarQube` in `ci.yml` analyzes each pull request. It downloads the coverage report of the job `Test`, runs the SonarQube scanner and waits for the quality gate (`sonar.qualitygate.wait=true`). If the quality gate fails, the job fails, and the pull request cannot be merged. SonarQube Cloud also reports the result as a comment and check on the pull request.

The workflows authenticate with secretless analysis: the SonarQube Auth action exchanges the GitHub OIDC token of the job for a project-scoped token that is valid for 30 minutes. No SonarQube token is stored in the repository. Secretless analysis is enabled in the SonarQube Cloud organization settings under *Analysis*.

GitHub does not grant the OIDC permission to workflows of pull requests from forks. For these pull requests, the job `SonarQube` fails with a message that refers to [`CONTRIBUTING.md`](../CONTRIBUTING.md#pull-requests-from-forks). An analysis in a separate workflow with elevated permissions (`workflow_run` or `pull_request_target`) is deliberately not used: it would check out code from the fork in a job that holds credentials, which SonarQube itself reports as a vulnerability (rule `githubactions:S7631`).

`release.yml` analyzes `main` with the released version as project version (`sonar.projectVersion`). Because the project uses the new code definition *Previous version*, the period that counts as new code starts again with every release.

### Constraints

- The tag is created by `gh release create` in the same workflow run. Tags created with the workflow token do not trigger other workflows, which is why build and release run in one workflow.
- `release.yml` runs with `concurrency: release`. Two merges in quick succession are processed one after the other, so both runs cannot compute the same version.
- If a build target fails, no release is published. The merge stays on `main`, and the next releasable merge includes its changes.

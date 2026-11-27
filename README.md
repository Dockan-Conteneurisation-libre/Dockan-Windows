# [ARCHIVÉ / ARCHIVED] Arrêt définitif de Dockan-Windows

> **Décision officielle :**
>
> « Nous arrêtons la version Windows parce que c'est un tracker de Microsoft capitaliste et nous maintenons plus ce support. »
>
> Comme nous sommes contre cela, nous refusons de continuer le développement de la version Windows. Ce dépôt est archivé définitivement. Utilisez Dockan sous GNU/Linux.

---

<p align="center">
  <img src="docs/dockan-logo-large.svg" alt="Dockan logo" width="140">
</p>

<h1 align="center">Dockan Windows</h1>

<p align="center">
  Native Windows port of Dockan.
</p>

<p align="center">
  <a href="https://dockan-windows.netlify.app/">Website</a>
</p>

Dockan Windows is the native Windows port of Dockan.

This repository is copied from the Linux Dockan codebase, then adapted to use
Windows container APIs and Windows packaging. The target is the same Dockan CLI
workflow on Windows, backed by HCS, HNS, mapped directories, scheduled tasks,
and Windows container image metadata.

## Status

Implemented in this Windows tree:

- same Dockan CLI surface as Linux
- Windows `amd64` and `arm64` builds
- GitHub Release packages for `.exe` and `.zip`
- PowerShell installer for user installs
- HCS integration for native Windows containers
- HNS integration for native Windows networks, endpoints, and published ports
- volume mounts through HCS `MappedDirectories`
- autostart through Windows scheduled tasks
- CPU and memory values mapped into HCS configuration
- Dockanfile Windows command metadata
- Windows base metadata through `windows.layers`

Not supported in this Windows port yet:

- Dockan Panel
- Linux `rootfs/` images running as native Windows containers
- Linux package-manager flows such as `apt`, `dnf`, `apk`, `pacman`, or
  `zypper`
- Linux systemd services

Before calling the port production-ready, it still needs end-to-end validation
on a real Windows host with Windows Containers enabled and real Windows
container layers.

## Requirements

- Windows 10/11 Pro, Enterprise, Education, or Windows Server
- Windows Containers enabled
- `vmcompute` and `hns` services running
- elevated PowerShell for runtime and network operations

```powershell
Get-Service vmcompute
Get-Service hns
```

## Install

Install from the latest Dockan-Windows GitHub Release:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/Dockan-Conteneurisation-libre/Dockan-Windows/main/scripts/install.ps1 | iex"
```

Short PowerShell form:

```powershell
irm https://raw.githubusercontent.com/Dockan-Conteneurisation-libre/Dockan-Windows/main/scripts/install.ps1 | iex
```

Install a specific release:

```powershell
$env:VERSION = "v0.1.0"
irm https://raw.githubusercontent.com/Dockan-Conteneurisation-libre/Dockan-Windows/main/scripts/install.ps1 | iex
```

Default user install path:

```text
%LOCALAPPDATA%\Dockan\bin\dockan.exe
```

Use Dockan immediately in the current PowerShell session:

```powershell
$env:PATH = "$env:LOCALAPPDATA\Dockan\bin;$env:PATH"
dockan version
dockan doctor
```

Or run it with the full path:

```powershell
& "$env:LOCALAPPDATA\Dockan\bin\dockan.exe" doctor
```

Add Dockan permanently to the user `PATH`:

```powershell
$dockanBin = "$env:LOCALAPPDATA\Dockan\bin"
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$dockanBin*") {
  [Environment]::SetEnvironmentVariable("Path", "$dockanBin;$userPath", "User")
}
```

Close and reopen PowerShell after changing the permanent `PATH`.

Check the machine:

```powershell
dockan version
dockan doctor
dockan ps -a --scope all
```

If `dockan doctor` reports `vmcompute` or `hns` as absent or stopped, enable
Windows Containers from an elevated PowerShell, then reboot:

```powershell
Enable-WindowsOptionalFeature -Online -FeatureName Microsoft-Hyper-V,Containers -All
Restart-Computer
```

After reboot:

```powershell
Start-Service vmcompute
Start-Service hns
dockan doctor
```

Expected doctor result for runtime work:

```text
Dockan Windows doctor
  hôte Windows:     ok
  administrateur:   ok
  vmcompute:        ok
  hns:              ok
  isolation auto:   windows-hcs
```

## Build

Build on Windows:

```powershell
go test ./...
go build -trimpath -o dockan.exe .\cmd\dockan.go
```

Cross-build:

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dockan-windows-amd64.exe ./cmd/dockan.go
GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -o dockan-windows-arm64.exe ./cmd/dockan.go
```

Build release packages:

```bash
make packages VERSION=v0.1.0
```

The package step creates:

```text
dockan-windows-amd64.exe
dockan-windows-amd64.zip
dockan-windows-arm64.exe
dockan-windows-arm64.zip
SHA256SUMS
```

## Windows Images

Native Windows containers do not run a Linux `rootfs/`. They require real
Windows container layers. A Windows Dockan image must define HCS metadata in
`meta.conf`.

```text
name=myapp
tag=myapp:windows
windows.layers=base-layer-id=C:\ProgramData\Dockan\layers\base,app-layer-id=C:\ProgramData\Dockan\layers\app
windows.layerFolderPath=C:\ProgramData\Dockan\scratch\myapp
windows.command=cmd.exe /S /C C:\app\start.cmd
windows.workdir=C:\app
windows.hvPartition=false
```

If `windows.layers` is missing, Dockan refuses to start the image because HCS
cannot boot a Linux-style rootfs as a native Windows container.

## Compose On Windows

Create a `dockan.yml` with Windows paths, a Windows command, and a native
Windows image:

```yaml
name: myapp

services:
  web:
    image: myapp:windows
    command: cmd.exe /S /C C:\app\start.cmd
    ports:
      - 8080:80
    volumes:
      - data:C:\app\data
    network: appnet
    restart: always

networks:
  - appnet

volumes:
  - data
```

Run it from an elevated PowerShell:

```powershell
dockan network create appnet --driver nat
dockan compose up -f .\dockan.yml
```

Check and stop it:

```powershell
dockan ps -a
dockan logs web
dockan exec web cmd.exe /C echo ok
dockan compose down -f .\dockan.yml
```

`image: myapp:windows` must be a real Windows image with HCS metadata such as
`windows.layers`. A Linux rootfs or Linux image cannot run as a native Windows
container.

## Validation Checklist

Run these checks on a real Windows host:

```powershell
dockan version
dockan doctor
dockan images
dockan network create appnet --driver nat
dockan network ls
dockan run -d --name web --network appnet -p 8080:80 myapp:windows
dockan ps -a
dockan logs web
dockan exec web cmd.exe /C echo ok
dockan health web
dockan stop web
dockan rm web
```

Compose:

```powershell
dockan compose up -f dockan.yml
dockan compose health -f dockan.yml
dockan compose down -f dockan.yml
```

Autostart:

```powershell
dockan compose autostart -f C:\srv\myapp\dockan.yml --name myapp
dockan service enable --name myapp
dockan service disable --name myapp
dockan service uninstall --name myapp
```

## Small Windows Test App

A ready-to-run Compose example is available in:

```text
examples\windows-powershell-web
```

It runs a tiny PowerShell HTTP server in a native Windows container and checks
HCS startup, HNS networking, published ports, and read-only bind mounts.

```powershell
cd .\examples\windows-powershell-web
dockan compose up -f .\dockan.yml
Invoke-RestMethod http://127.0.0.1:8080/
dockan compose down -f .\dockan.yml
```

## Backend Differences

| Area | Linux Dockan | Dockan Windows |
| --- | --- | --- |
| Containers | Linux isolation backends | HCS |
| Network | Linux networking | HNS |
| Services | systemd | scheduled tasks |
| Volumes | bind mounts or links | HCS mapped directories |
| Images | Linux `rootfs/` | Windows HCS layers |

The user workflow aims to stay aligned with Linux Dockan, but the runtime
backend, image metadata, and host requirements are Windows-specific.

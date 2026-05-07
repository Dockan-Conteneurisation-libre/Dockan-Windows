# Dockan Windows

Dockan Windows is the native Windows port of Dockan.

It uses Windows APIs for containers, networks, services, volumes, and release
packages:

- HCS for native Windows containers
- HNS for Windows networks, endpoints, and published ports
- HCS `MappedDirectories` for volume mounts
- Windows scheduled tasks for autostart
- Windows `.exe` and `.zip` release assets
- PowerShell installation through `scripts/install.ps1`

## Install

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/Dockan-Conteneurisation-libre/Dockan-Windows/main/scripts/install.ps1 | iex"
```

Short form:

```powershell
irm https://raw.githubusercontent.com/Dockan-Conteneurisation-libre/Dockan-Windows/main/scripts/install.ps1 | iex
```

Default install path:

```text
%LOCALAPPDATA%\Dockan\bin\dockan.exe
```

## Requirements

- Windows 10/11 Pro, Enterprise, Education, or Windows Server
- Windows Containers enabled
- `vmcompute` and `hns` services running
- elevated PowerShell for runtime and network operations

```powershell
Get-Service vmcompute
Get-Service hns
```

## What Is Not Supported Yet

- Dockan Panel
- Linux `rootfs/` images running as native Windows containers
- Linux package-manager flows such as `apt`, `dnf`, `apk`, `pacman`, or
  `zypper`
- Linux systemd units

## Windows Images

Native Windows containers require real Windows container layers:

```text
windows.layers=base-layer-id=C:\ProgramData\Dockan\layers\base,app-layer-id=C:\ProgramData\Dockan\layers\app
windows.layerFolderPath=C:\ProgramData\Dockan\scratch\myapp
windows.command=cmd.exe /S /C C:\app\start.cmd
windows.workdir=C:\app
windows.hvPartition=false
```

## Compose On Windows

Create `dockan.yml` with a Windows image, Windows command, Windows volume path,
and HNS network:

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

Run from elevated PowerShell:

```powershell
dockan network create appnet --driver nat
dockan compose up -f .\dockan.yml
```

Stop:

```powershell
dockan compose down -f .\dockan.yml
```

The image must be a native Windows image with `windows.layers`; Linux rootfs
images are not supported.

## Validation

```powershell
dockan version
dockan doctor
dockan network create appnet --driver nat
dockan run -d --name web --network appnet -p 8080:80 myapp:windows
dockan exec web cmd.exe /C echo ok
dockan stop web
dockan rm web
```

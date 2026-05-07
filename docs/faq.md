# Dockan Windows FAQ

## Is the Windows port finished?

The Windows backend code is in place, but the port still needs real end-to-end
validation on Windows with Windows Containers enabled.

## Does Dockan Windows run Linux images?

No. Native Windows containers require Windows container layers. A Linux
`rootfs/` cannot be started by HCS as a native Windows container.

## Is Dockan Panel supported on Windows?

No. Dockan Panel remains Linux-only documentation for now. The Windows port does
not provide validated Panel install or run commands.

## Which services are required?

Check these from PowerShell:

```powershell
Get-Service vmcompute
Get-Service hns
```

## How do I install it?

```powershell
irm https://raw.githubusercontent.com/Dockan-Conteneurisation-libre/Dockan-Windows/main/scripts/install.ps1 | iex
```

The default install path is:

```text
%LOCALAPPDATA%\Dockan\bin\dockan.exe
```

## How are networks handled?

Dockan Windows uses HNS networks and HNS endpoints. Published ports are mapped
through Windows networking, not Linux bridge or namespace tooling.

## How is autostart handled?

Dockan Windows uses Windows scheduled tasks, not systemd units.

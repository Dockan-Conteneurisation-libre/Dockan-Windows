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

## PowerShell says `dockan` is not recognized. What should I do?

The installer places `dockan.exe` in the user install directory. Use it
immediately in the current PowerShell session with:

```powershell
$env:PATH = "$env:LOCALAPPDATA\Dockan\bin;$env:PATH"
dockan doctor
```

You can also run it with the full path:

```powershell
& "$env:LOCALAPPDATA\Dockan\bin\dockan.exe" doctor
```

To make the `PATH` change permanent for your Windows user:

```powershell
$dockanBin = "$env:LOCALAPPDATA\Dockan\bin"
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$dockanBin*") {
  [Environment]::SetEnvironmentVariable("Path", "$dockanBin;$userPath", "User")
}
```

Close and reopen PowerShell after changing the permanent `PATH`.

## `dockan doctor` says `vmcompute` or `hns` is absent or stopped. What should I do?

Enable Windows Containers from an elevated PowerShell, then reboot:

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

The runtime-ready result should show:

```text
Dockan Windows doctor
  hôte Windows:     ok
  administrateur:   ok
  vmcompute:        ok
  hns:              ok
  isolation auto:   windows-hcs
```

## How are networks handled?

Dockan Windows uses HNS networks and HNS endpoints. Published ports are mapped
through Windows networking, not Linux bridge or namespace tooling.

## How is autostart handled?

Dockan Windows uses Windows scheduled tasks, not systemd units.

# Dockan Windows Production Checklist

Dockan Windows should not be treated as production-ready until it passes
end-to-end validation on the target Windows host.

## Host Checks

```powershell
Get-Service vmcompute
Get-Service hns
dockan version
dockan doctor
```

Required:

- Windows Containers enabled
- administrator rights for runtime and network operations
- real Windows container layers
- validated HNS network and port mappings
- validated volume mounts through HCS `MappedDirectories`
- validated scheduled-task autostart

## Runtime Checks

```powershell
dockan network create prodnet --driver nat
dockan run -d --name web --network prodnet -p 8080:80 myapp:windows
dockan ps -a
dockan logs web
dockan exec web cmd.exe /C echo ok
dockan health web
dockan stop web
dockan rm web
```

## Compose Checks

```powershell
dockan compose up -f C:\srv\myapp\dockan.yml
dockan compose health -f C:\srv\myapp\dockan.yml
dockan compose down -f C:\srv\myapp\dockan.yml
```

## Autostart Checks

```powershell
dockan compose autostart -f C:\srv\myapp\dockan.yml --name myapp
dockan service enable --name myapp
dockan service disable --name myapp
dockan service uninstall --name myapp
```

## Not Included

Dockan Panel is not supported in the Windows port yet.

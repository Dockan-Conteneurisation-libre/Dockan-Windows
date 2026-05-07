# Dockan Windows PowerShell Web Test

Small native Windows container app for checking Dockan Windows runtime behavior:

- HCS container start
- HNS NAT network
- published port `8080:8080`
- read-only bind mount into `C:\app`
- Compose lifecycle

This example expects a real Windows base image already imported as
`servercore:ltsc2022`.

## 1. Check the host

Run from an elevated PowerShell:

```powershell
dockan doctor
```

The runtime-ready result should show `vmcompute: ok`, `hns: ok`, and
`isolation auto: windows-hcs`.

## 2. Import a Windows base if needed

If `servercore:ltsc2022` is not already available in Dockan, import a local
Windows base folder:

```powershell
dockan base import servercore:ltsc2022 C:\Dockan\bases\servercore-ltsc2022
```

The source can be either a Dockan Windows base image folder with `meta.conf`, or
a folder containing Windows container layers.

## 3. Start the app

```powershell
cd C:\path\to\Dockan-Windows\examples\windows-powershell-web
dockan compose up -f .\dockan.yml
```

## 4. Test HTTP

```powershell
Invoke-RestMethod http://127.0.0.1:8080/
```

Expected response:

```json
{"app":"dockan-windows-test","status":"ok","port":8080}
```

The response also includes the Windows container hostname and current time.

## 5. Stop and clean

```powershell
dockan compose down -f .\dockan.yml
```


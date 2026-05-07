# Dockan Windows Developer Notes

Use this page for Windows-specific development and packaging.

## Build

```powershell
go test ./...
go build -trimpath -o dockan.exe .\cmd\dockan.go
```

Cross-build:

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o dockan-windows-amd64.exe ./cmd/dockan.go
GOOS=windows GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -o dockan-windows-arm64.exe ./cmd/dockan.go
```

## Package

```bash
make packages VERSION=v0.1.0
```

Expected release assets:

```text
dockan-windows-amd64.exe
dockan-windows-amd64.zip
dockan-windows-arm64.exe
dockan-windows-arm64.zip
SHA256SUMS
```

## Windows Backends

- containers: HCS
- networks: HNS
- volumes: HCS mapped directories
- services/autostart: Windows scheduled tasks
- image metadata: `windows.layers`, `windows.layerFolderPath`,
  `windows.command`, `windows.workdir`, `windows.hvPartition`

## Validation

Run functional checks on a real Windows host. Cross-compilation only proves that
the code builds; it does not prove HCS/HNS runtime behavior.

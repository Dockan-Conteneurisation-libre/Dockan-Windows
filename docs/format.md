# Dockan Windows Format

Dockan Windows keeps the Dockanfile workflow, but native Windows containers
require Windows-compatible commands and Windows container layers.

## Dockanfile

Example:

```dockerfile
FROM windows-base:local
LABEL org.opencontainers.image.title=MyApp
WORKDIR C:\app
COPY . C:\app
CMD cmd.exe /S /C C:\app\start.cmd
```

Build:

```powershell
dockan build -t myapp:windows .
```

Run:

```powershell
dockan run myapp:windows
```

## Windows Metadata

Native Windows images must provide HCS metadata in `meta.conf`:

```text
windows.layers=base-layer-id=C:\ProgramData\Dockan\layers\base,app-layer-id=C:\ProgramData\Dockan\layers\app
windows.layerFolderPath=C:\ProgramData\Dockan\scratch\myapp
windows.command=cmd.exe /S /C C:\app\start.cmd
windows.workdir=C:\app
windows.hvPartition=false
```

`windows.layers` is required. Without real Windows container layers, HCS cannot
start the container.

## Supported Instructions

- `FROM`
- `COPY`
- `ADD`
- `RUN`
- `CMD`
- `ENTRYPOINT`
- `ENV`
- `WORKDIR`
- `EXPOSE`
- `VOLUME`
- `LABEL`
- `ARG`
- `USER`
- `SHELL`
- `STOPSIGNAL`
- `HEALTHCHECK`

Linux shell commands and Linux package-manager commands are not native Windows
container instructions.

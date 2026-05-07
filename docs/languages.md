# Dockan Windows App Notes

Dockan Windows runs native Windows container workloads. Apps must be packaged
with Windows-compatible commands and real Windows container layers.

## Image Metadata

```text
windows.layers=base-layer-id=C:\ProgramData\Dockan\layers\base,app-layer-id=C:\ProgramData\Dockan\layers\app
windows.layerFolderPath=C:\ProgramData\Dockan\scratch\myapp
windows.command=cmd.exe /S /C C:\app\start.cmd
windows.workdir=C:\app
windows.hvPartition=false
```

## Commands

Use Windows commands in Dockanfile metadata. For example:

```dockerfile
CMD cmd.exe /S /C C:\app\start.cmd
```

Linux shell scripts, Linux binaries, and Linux package-manager instructions are
not native Windows container workloads.

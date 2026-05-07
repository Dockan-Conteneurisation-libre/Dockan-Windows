# Export And Import On Windows

Dockan Windows stays local. To share a Windows app, share the project files,
tag images, or import prepared Windows container layer metadata.

## Built Images

```powershell
dockan build -t myapp:windows .
dockan images
dockan tag myapp:windows myapp:v1
dockan rmi myapp:v1
```

## Windows Bases

Native Windows containers require Windows container layers. A base image must
carry Windows HCS metadata such as:

```text
windows.layers=base-layer-id=C:\ProgramData\Dockan\layers\base
windows.layerFolderPath=C:\ProgramData\Dockan\scratch\base
windows.command=cmd.exe
windows.workdir=C:\
windows.hvPartition=false
```

Linux rootfs archives are not valid native Windows container bases.

# Python On Dockan Windows

Python apps on Dockan Windows must run inside a native Windows container image.
That means the image needs Windows container layers and a Windows-compatible
Python runtime.

Example Dockanfile shape:

```dockerfile
FROM windows-python:local
WORKDIR C:\app
COPY . C:\app
CMD py C:\app\main.py
```

The base image must provide Windows HCS metadata such as:

```text
windows.layers=base-layer-id=C:\ProgramData\Dockan\layers\python
windows.layerFolderPath=C:\ProgramData\Dockan\scratch\python-app
windows.command=py C:\app\main.py
windows.workdir=C:\app
windows.hvPartition=false
```

Linux Python rootfs folders are not native Windows container bases.

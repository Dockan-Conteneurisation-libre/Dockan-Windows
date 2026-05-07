#!/usr/bin/env sh
set -eu

cat >&2 <<'EOF'
The Linux server acceptance script is not used in Dockan-Windows.

Run Windows validation from an elevated PowerShell on a Windows host:

  dockan version
  dockan doctor
  dockan network create appnet --driver nat
  dockan run -d --name web --network appnet -p 8080:80 myapp:windows
  dockan exec web cmd.exe /C echo ok
  dockan stop web
  dockan rm web
EOF

exit 1

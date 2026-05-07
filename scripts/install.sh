#!/usr/bin/env sh
set -eu

cat >&2 <<'EOF'
Dockan-Windows uses the PowerShell installer.

Run this from PowerShell:

  irm https://raw.githubusercontent.com/Dockan-Conteneurisation-libre/Dockan-Windows/main/scripts/install.ps1 | iex

Or from cmd.exe:

  powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://raw.githubusercontent.com/Dockan-Conteneurisation-libre/Dockan-Windows/main/scripts/install.ps1 | iex"
EOF

exit 1

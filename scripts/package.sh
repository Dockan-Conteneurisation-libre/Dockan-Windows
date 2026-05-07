#!/usr/bin/env sh
set -eu

VERSION="${VERSION:-dev}"
DIST="${DIST:-dist}"

mkdir -p "$DIST/packages"

for bin in "$DIST"/dockan-windows-*.exe; do
  [ -f "$bin" ] || continue
  name="$(basename "$bin" .exe)"
  exe_name="$(basename "$bin")"
  archive="$DIST/packages/${name}-${VERSION}.zip"
  plain_archive="$DIST/packages/${name}.zip"
  raw_exe="$DIST/packages/${exe_name}"
  tmp="$DIST/packages/${name}-${VERSION}"
  rm -rf "$tmp"
  mkdir -p "$tmp/bin"
  cp "$bin" "$tmp/bin/dockan.exe"
  if [ -f "scripts/install.ps1" ]; then
    mkdir -p "$tmp/scripts"
    cp "scripts/install.ps1" "$tmp/scripts/install.ps1"
  fi
  if ! command -v zip >/dev/null 2>&1; then
    printf 'Erreur: zip est requis pour créer les archives Windows.\n' >&2
    exit 1
  fi
  (
    cd "$tmp"
    zip -qr "../$(basename "$archive")" .
  )
  cp "$archive" "$plain_archive"
  cp "$bin" "$raw_exe"
  rm -rf "$tmp"
  echo "$archive"
  echo "$plain_archive"
  echo "$raw_exe"
done

if command -v sha256sum >/dev/null 2>&1; then
  (
    cd "$DIST/packages"
    sha256sum * > SHA256SUMS
  )
fi

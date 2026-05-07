param(
  [string]$Repo = "Dockan-Conteneurisation-libre/Dockan-Windows",
  [string]$Version = "latest",
  [string]$Prefix = "",
  [string]$Arch = "auto",
  [ValidateSet("auto", "release", "source")]
  [string]$InstallSource = "auto",
  [string]$Go = "go"
)

$ErrorActionPreference = "Stop"

if ($env:REPO -and $Repo -eq "Dockan-Conteneurisation-libre/Dockan-Windows") {
  $Repo = $env:REPO
}
if ($env:VERSION -and $Version -eq "latest") {
  $Version = $env:VERSION
}
if ([string]::IsNullOrWhiteSpace($Prefix)) {
  if ([string]::IsNullOrWhiteSpace($env:LOCALAPPDATA)) {
    $Prefix = Join-Path $env:USERPROFILE "AppData\Local\Dockan"
  } else {
    $Prefix = Join-Path $env:LOCALAPPDATA "Dockan"
  }
}
if ($env:PREFIX) {
  $Prefix = $env:PREFIX
}
if ($env:ARCH -and $Arch -eq "auto") {
  $Arch = $env:ARCH
}
if ($env:INSTALL_SOURCE -and $InstallSource -eq "auto") {
  $InstallSource = $env:INSTALL_SOURCE
}
if (@("auto", "release", "source") -notcontains $InstallSource) {
  throw "Erreur: INSTALL_SOURCE doit etre auto, release ou source"
}

function Info {
  param([string]$Message)
  Write-Host $Message
}

function Fail {
  param([string]$Message)
  throw "Erreur: $Message"
}

function Get-DockanArch {
  if ($Arch -ne "auto") {
    return $Arch
  }

  $machine = [string]$env:PROCESSOR_ARCHITEW6432
  if ([string]::IsNullOrWhiteSpace($machine)) {
    $machine = [string]$env:PROCESSOR_ARCHITECTURE
  }
  $machine = $machine.ToLowerInvariant()
  switch ($machine) {
    "amd64" { return "amd64" }
    "x64" { return "amd64" }
    "x86_64" { return "amd64" }
    "arm64" { return "arm64" }
    "aarch64" { return "arm64" }
    default { Fail "architecture non supportee: $machine" }
  }
}

function Get-ReleaseUrl {
  param([string]$Asset)

  if ($Version -eq "latest") {
    return "https://github.com/$Repo/releases/latest/download/$Asset"
  }

  return "https://github.com/$Repo/releases/download/$Version/$Asset"
}

function Download-File {
  param(
    [string]$Url,
    [string]$OutFile
  )

  try {
    if ([Net.ServicePointManager]::SecurityProtocol -band [Net.SecurityProtocolType]::Tls12) {
      # TLS 1.2 already enabled.
    } else {
      [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    }
    Invoke-WebRequest -Uri $Url -OutFile $OutFile -UseBasicParsing
    return $true
  } catch {
    Write-Verbose $_.Exception.Message
    return $false
  }
}

function Verify-Checksum {
  param(
    [string]$File,
    [string]$Asset
  )

  $sums = Join-Path $script:Tmp "SHA256SUMS"
  if (!(Download-File (Get-ReleaseUrl "SHA256SUMS") $sums)) {
    Info "Checksum absent sur la release, installation sans verification SHA256."
    return
  }

  $line = Get-Content $sums | Where-Object { $_ -match "\s+$([regex]::Escape($Asset))$" } | Select-Object -First 1
  if (!$line) {
    Fail "checksum introuvable pour $Asset"
  }

  $expected = ($line -split "\s+")[0].ToLowerInvariant()
  $actual = (Get-FileHash -Algorithm SHA256 $File).Hash.ToLowerInvariant()
  if ($actual -ne $expected) {
    Fail "checksum invalide pour $Asset"
  }
}

function Install-File {
  param([string]$Source)

  $bin = Join-Path $Prefix "bin"
  New-Item -ItemType Directory -Force -Path $bin | Out-Null

  $target = Join-Path $bin "dockan.exe"
  $tmpTarget = Join-Path $bin ".dockan.tmp.exe"
  Copy-Item -Force $Source $tmpTarget
  Move-Item -Force $tmpTarget $target

  Info "Dockan Windows installe dans $target"
  if (($env:PATH -split ";") -notcontains $bin) {
    Info "Note: $bin n'est pas dans PATH."
    Info "Ajoutez-le avec:"
    Info "  `$env:PATH = `"$bin;`$env:PATH`""
  }
  Info "Essayez: dockan doctor"
}

function Install-FromRelease {
  $platformArch = Get-DockanArch
  $zipAsset = "dockan-windows-$platformArch.zip"
  $exeAsset = "dockan-windows-$platformArch.exe"

  $zipPath = Join-Path $script:Tmp $zipAsset
  if (Download-File (Get-ReleaseUrl $zipAsset) $zipPath) {
    Verify-Checksum $zipPath $zipAsset

    $unpack = Join-Path $script:Tmp "unpack"
    New-Item -ItemType Directory -Force -Path $unpack | Out-Null
    Expand-Archive -Force -Path $zipPath -DestinationPath $unpack

    $candidate = Join-Path $unpack "bin\dockan.exe"
    if (!(Test-Path $candidate)) {
      $candidate = Join-Path $unpack "dockan.exe"
    }
    if (!(Test-Path $candidate)) {
      Fail "archive release invalide: $zipAsset"
    }

    Install-File $candidate
    return $true
  }

  $exePath = Join-Path $script:Tmp "dockan.exe"
  if (Download-File (Get-ReleaseUrl $exeAsset) $exePath) {
    Verify-Checksum $exePath $exeAsset
    Install-File $exePath
    return $true
  }

  return $false
}

function Install-FromSource {
  if (!(Test-Path ".\cmd\dockan.go")) {
    return $false
  }

  $goCommand = Get-Command $Go -ErrorAction SilentlyContinue
  if (!$goCommand) {
    Fail "Go est requis pour construire Dockan Windows depuis les sources"
  }

  $out = Join-Path $script:Tmp "dockan.exe"
  & $Go build -trimpath -ldflags "-s -w" -o $out .\cmd\dockan.go
  if ($LASTEXITCODE -ne 0) {
    Fail "build Go impossible"
  }

  Install-File $out
  return $true
}

$script:Tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("dockan-install-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $script:Tmp | Out-Null

try {
  switch ($InstallSource) {
    "release" {
      if (!(Install-FromRelease)) {
        Fail "release introuvable pour windows-$(Get-DockanArch)"
      }
    }
    "source" {
      if (!(Install-FromSource)) {
        Fail "lancez ce script depuis le depot Dockan-Windows"
      }
    }
    "auto" {
      if (!(Install-FromRelease)) {
        Info "Release introuvable, tentative de build local..."
        if (!(Install-FromSource)) {
          Fail "impossible d'installer: release absente et sources locales introuvables"
        }
      }
    }
  }
} finally {
  Remove-Item -Recurse -Force $script:Tmp -ErrorAction SilentlyContinue
}

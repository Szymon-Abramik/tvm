# tvm instalator dla Windows PowerShell / PowerShell Core
# Uruchom: powershell -ExecutionPolicy Bypass -File install.ps1

$ErrorActionPreference = "Stop"
$TVM_DIR = if ($env:TVM_DIR) { $env:TVM_DIR } else { "$HOME\.tvm" }
$BINDIR = "$TVM_DIR\bin"

Write-Host "=== Budowanie tvm ===" -ForegroundColor Cyan
Set-Location $PSScriptRoot
if (-not (Test-Path $BINDIR)) {
  New-Item -ItemType Directory -Path $BINDIR -Force | Out-Null
}
go build -buildvcs=false -o "$BINDIR\tvm.exe" .\cmd\tvm\
Write-Host "  binarka: $BINDIR\tvm.exe"

Write-Host "`n=== Init default config ===" -ForegroundColor Cyan
if (-not (Test-Path "$TVM_DIR\config.toml")) {
  & "$BINDIR\tvm.exe" default node@lts java@lts
  if (Test-Path "$TVM_DIR\config.toml") {
    Write-Host "  utworzono $TVM_DIR\config.toml"
  } else {
    throw "nie utworzono $TVM_DIR\config.toml"
  }
} else {
  Write-Host "  $TVM_DIR\config.toml juz istnieje, pomijam"
}

Write-Host "`n=== Dodawanie hooka do profilu PowerShell ===" -ForegroundColor Cyan
$profilePath = $PROFILE
$profileDir = Split-Path $profilePath -Parent
if (-not (Test-Path $profileDir)) { New-Item -ItemType Directory -Path $profileDir -Force | Out-Null }

$blockStart = "# >>> tvm shell integration >>>"
$blockEnd   = "# <<< tvm shell integration <<<"

# Generowanie hooka przez tvm
$hookScript = & "$BINDIR\tvm.exe" hook powershell 2>$null

$block = @"
$blockStart
`$env:TVM_DIR = "$TVM_DIR"
`$env:Path = "$BINDIR;`$env:Path"
$hookScript
$blockEnd
"@

if (Test-Path $profilePath) {
  $currentContent = Get-Content $profilePath -Raw
  if ($currentContent -match [regex]::Escape($blockStart)) {
    # Replace existing block
    $newContent = $currentContent -replace "(?s)$([regex]::Escape($blockStart)).*?$([regex]::Escape($blockEnd))", $block
    Set-Content -Path $profilePath -Value $newContent
    Write-Host "  hook zaktualizowany w $profilePath"
  } else {
    Add-Content -Path $profilePath -Value "`n$block"
    Write-Host "  dodano hook do $profilePath"
  }
} else {
  Set-Content -Path $profilePath -Value $block
  Write-Host "  utworzono $profilePath z hookiem"
}

Write-Host "`n=== Gotowe ===" -ForegroundColor Green
Write-Host "Otworz nowy terminal PowerShell lub: . `$PROFILE"
Write-Host "Sprawdz: tvm current"

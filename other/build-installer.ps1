param(
  [string]$SourceExe = "bin\Smurfy.exe",
  [string]$OutputExe = "bin\Smurfy-Setup.exe",
  [string]$GoExe = ""
)

$ErrorActionPreference = "Stop"

$repoRoot = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
Set-Location $repoRoot

if ([string]::IsNullOrWhiteSpace($GoExe)) {
  if (Test-Path ".\.codex-bin\go\bin\go.exe") {
    $GoExe = (Resolve-Path ".\.codex-bin\go\bin\go.exe").Path
  } else {
    $GoExe = "go"
  }
}

$srcFull = (Resolve-Path $SourceExe).Path
$payloadPath = Join-Path $repoRoot "cmd\installer\payload\Smurfy.exe.gz"
$payloadBackup = [System.IO.File]::ReadAllBytes($payloadPath)
$sysoPath = Join-Path $repoRoot "cmd\installer\installer_windows_amd64.syso"

try {
  Write-Host "Compressing $srcFull -> $payloadPath..."
  $inStream = [System.IO.File]::OpenRead($srcFull)
  $outStream = [System.IO.File]::Create($payloadPath)
  $gzStream = New-Object System.IO.Compression.GzipStream($outStream, [System.IO.Compression.CompressionLevel]::Optimal)
  $inStream.CopyTo($gzStream)
  $gzStream.Dispose()
  $outStream.Dispose()
  $inStream.Dispose()

  $gzSizeMB = [math]::Round((Get-Item $payloadPath).Length / 1MB, 2)
  Write-Host "Compressed payload: $gzSizeMB MB"

  # Generate Windows .syso resource with Smurfy icon and manifest
  $genScript = Join-Path $env:TEMP "smurfy_inst_syso.go"
  @'
package main

import (
	"log"
	"os"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

func main() {
	rs := winres.ResourceSet{}
	icoFile, err := os.Open("build/windows/icon.ico")
	if err != nil {
		log.Fatal(err)
	}
	defer icoFile.Close()
	icon, err := winres.LoadICO(icoFile)
	if err != nil {
		log.Fatal(err)
	}
	if err := rs.SetIcon(winres.ID(1), icon); err != nil {
		log.Fatal(err)
	}
	manifest, err := os.ReadFile("build/windows/wails.exe.manifest")
	if err != nil {
		log.Fatal(err)
	}
	if err := rs.Set(winres.RT_MANIFEST, winres.ID(1), 0x0409, manifest); err != nil {
		log.Fatal(err)
	}
	vi := version.Info{}
	vi.SetFileVersion("0.1.3.0")
	vi.SetProductVersion("0.1.3.0")
	vi.Set(0x0409, version.ProductName, "Smurfy Setup")
	vi.Set(0x0409, version.FileDescription, "Smurfy Installer")
	vi.Set(0x0409, version.OriginalFilename, "Smurfy-Setup.exe")
	rs.SetVersionInfo(vi)

	out, err := os.Create("cmd/installer/installer_windows_amd64.syso")
	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()
	if err := rs.WriteObject(out, winres.ArchAMD64); err != nil {
		log.Fatal(err)
	}
}
'@ | Set-Content -Encoding UTF8 $genScript

  & $GoExe run $genScript
  if ($LASTEXITCODE -ne 0) { throw "Failed to generate installer .syso" }
  Remove-Item -Force -ErrorAction SilentlyContinue $genScript

  Write-Host "Building $OutputExe..."
  & $GoExe build -tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui" -o $OutputExe ./cmd/installer
  if ($LASTEXITCODE -ne 0) { throw "Failed to build $OutputExe" }

  $outSizeMB = [math]::Round((Get-Item $OutputExe).Length / 1MB, 2)
  Write-Host "Built $OutputExe ($outSizeMB MB)"
} finally {
  [System.IO.File]::WriteAllBytes($payloadPath, $payloadBackup)
  Remove-Item -Force -ErrorAction SilentlyContinue $sysoPath
}

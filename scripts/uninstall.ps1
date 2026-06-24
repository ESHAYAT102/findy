param()

$ErrorActionPreference = "Stop"

$BinaryName = "findy.exe"
$InstallDir = Join-Path $HOME ".local\bin"

function Remove-Binary {
    param(
        [string]$Path,
        [string]$Name
    )

    if (Test-Path $Path) {
        Remove-Item -Force $Path
        Write-Host "removed $Name from $Path"
    }
    else {
        Write-Host "$Name was not found at $Path"
    }
}

Remove-Binary -Path (Join-Path $InstallDir $BinaryName) -Name $BinaryName

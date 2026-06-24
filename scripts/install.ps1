param()

$ErrorActionPreference = "Stop"

$RepoUrl = "https://github.com/ESHAYAT102/findy.git"
$BinaryName = "findy.exe"
$InstallDir = Join-Path $HOME ".local\bin"
$CloneDir = $null

function Test-Command {
    param([string]$Name)

    [bool](Get-Command $Name -ErrorAction SilentlyContinue)
}

function Update-UserPath {
    $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $Entries = @()
    if ($UserPath) {
        $Entries = $UserPath -split ";"
    }

    if ($Entries -notcontains $InstallDir) {
        $NewPath = if ($UserPath) { "$UserPath;$InstallDir" } else { $InstallDir }
        [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
        $env:Path = if ($env:Path) { "$env:Path;$InstallDir" } else { $InstallDir }
        Write-Host "added $InstallDir to your user PATH"
        Write-Host "restart your terminal before running findy"
    }
}

try {
    if (-not (Test-Command go)) {
        throw "go is required to install findy"
    }

    if (-not (Test-Command git)) {
        throw "git is required to install findy"
    }

    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

    $CloneDir = Join-Path ([System.IO.Path]::GetTempPath()) "findy-$([System.Guid]::NewGuid())"
    Write-Host "cloning $RepoUrl"
    git clone --depth 1 $RepoUrl $CloneDir

    Write-Host "building findy"
    Push-Location $CloneDir
    try {
        go build -buildvcs=false -o (Join-Path $InstallDir $BinaryName) .
    }
    finally {
        Pop-Location
    }

    Write-Host "installed $BinaryName to $(Join-Path $InstallDir $BinaryName)"
    Update-UserPath
}
finally {
    if ($CloneDir -and (Test-Path $CloneDir)) {
        Remove-Item -Recurse -Force $CloneDir
    }
}

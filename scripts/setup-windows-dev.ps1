<#
.SYNOPSIS
  Prepare a Windows Server workstation (with WSL2) for GPU autoscaler development.
.DESCRIPTION
  Enables required Windows features, installs Ubuntu 24.04 WSL distribution, installs Docker Desktop,
  and bootstraps the Ubuntu environment with Terraform, Ansible, kubectl, helm, and kind.
  Run this script from an elevated PowerShell session. It is idempotent and can be re-executed after reboots.
#>

param(
  [switch]$SkipDockerInstall
)

$script:UbuntuDistroName = 'Ubuntu-24.04'
$script:UbuntuDisplayName = 'Ubuntu 24.04'

function Assert-Administrator {
  $currentIdentity = [Security.Principal.WindowsIdentity]::GetCurrent()
  $principal = New-Object Security.Principal.WindowsPrincipal($currentIdentity)
  if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Write-Error "This script must be run from an elevated PowerShell session."
    exit 1
  }
}

function Enable-WindowsFeatureIfNeeded {
  param(
    [string]$FeatureName
  )
  $featureState = (dism /online /Get-FeatureInfo /FeatureName:$FeatureName 2>$null | Select-String -Pattern 'State : (\w+)' | ForEach-Object { $_.Matches[0].Groups[1].Value })
  if ($featureState -ne 'Enabled') {
    Write-Host "Enabling $FeatureName..."
    dism /online /Enable-Feature /FeatureName:$FeatureName /All /NoRestart | Out-Null
    $script:RebootRequired = $true
  }
  else {
    Write-Host "$FeatureName already enabled."
  }
}

function Ensure-WSLDefaultVersion2 {
  try {
    $statusOutput = wsl.exe --status 2>$null
    if (($LASTEXITCODE -eq 0) -and ($statusOutput -match 'Default Version:\s*(\d+)')) {
      $currentDefault = [int]$Matches[1]
      if ($currentDefault -eq 2) {
        Write-Host "WSL default version already 2."
        return
      }
    }

    Write-Host "Setting WSL default version to 2..."
    wsl.exe --set-default-version 2 2>$null | Out-Null
    if ($LASTEXITCODE -eq 0) {
      Write-Host "WSL default version set to 2."
    }
    else {
      throw "wsl --set-default-version returned exit code $LASTEXITCODE"
    }
  }
  catch {
    Write-Warning "Failed to set WSL default version to 2. Ensure Windows is fully updated."
  }
}

function Ensure-UbuntuDistro {
  $ubuntuDisplay = $script:UbuntuDisplayName
  $installedDistros = & wsl.exe -l -q 2>$null | ForEach-Object { $_.Trim() } | Where-Object { $_ }

  if ($installedDistros) {
    $preferredName = $script:UbuntuDistroName
    $exactMatch = $installedDistros | Where-Object { $_ -ieq $preferredName }
    if (-not $exactMatch) {
      $ubuntu24Matches = $installedDistros | Where-Object { $_ -match '^Ubuntu.*24\.04' }
      if ($ubuntu24Matches) {
        $script:UbuntuDistroName = $ubuntu24Matches | Select-Object -First 1
        if ($script:UbuntuDistroName -ne $preferredName) {
          Write-Host "Detected existing Ubuntu 24.04 distro registered as '$($script:UbuntuDistroName)'."
        }
      }
    }
  }

  $ubuntuDistro = $script:UbuntuDistroName
  if (-not $installedDistros -or -not ($installedDistros | Where-Object { $_ -ieq $ubuntuDistro })) {
    Write-Host "Installing $ubuntuDisplay WSL distribution..."
    wsl --install -d $ubuntuDistro
    Write-Warning "Ubuntu installation initiated. Reboot, complete the initial Linux user setup, then rerun this script."
    exit 0
  }
  else {
    Write-Host "$ubuntuDisplay already installed as '$ubuntuDistro'."
  }

  # Verify the distro has been initialized with a user
  try {
    & wsl.exe -d $ubuntuDistro -- echo 'WSL ready' | Out-Null
  } catch {
    Write-Warning "Ubuntu WSL appears uninitialized. Launch the '$ubuntuDisplay' app once to create a user, then rerun the script."
    exit 0
  }
}

function Install-DockerDesktop {
  if ($SkipDockerInstall) {
    Write-Host "Skipping Docker Desktop installation per parameter."
    return
  }

  $dockerExe = Join-Path $env:ProgramFiles 'Docker\Docker\Docker Desktop.exe'
  if (Test-Path $dockerExe) {
    Write-Host "Docker Desktop already installed."
    return
  }

  $downloadUrl = 'https://desktop.docker.com/win/main/amd64/Docker%20Desktop%20Installer.exe'
  $installerPath = Join-Path $env:TEMP 'DockerDesktopInstaller.exe'
  Write-Host "Downloading Docker Desktop installer..."
  Invoke-WebRequest -Uri $downloadUrl -OutFile $installerPath -UseBasicParsing
  Write-Host "Installing Docker Desktop (quiet mode)..."
  Start-Process -FilePath $installerPath -ArgumentList 'install', '--quiet' -Wait
  Remove-Item $installerPath -ErrorAction SilentlyContinue
  Write-Host "Docker Desktop installation complete. Launch it once to finalize setup and enable WSL integration."
}

function Update-DockerSettings {
  $settingsPath = Join-Path $env:APPDATA 'Docker\settings.json'
  if (-not (Test-Path $settingsPath)) {
    Write-Warning "Docker settings file not found. Start Docker Desktop once, enable WSL integration for $($script:UbuntuDisplayName), then rerun this script to update settings automatically."
    return
  }

  $settings = Get-Content $settingsPath | Out-String | ConvertFrom-Json
  $settings | Add-Member -NotePropertyMembers @{ "autoStart" = $true } -Force
  $settings | Add-Member -NotePropertyMembers @{ "useWsl2" = $true } -Force
  $settings | Add-Member -NotePropertyMembers @{ "wslEngineEnabled" = $true } -Force
  if (-not $settings.WSLIntegrations) {
    $settings | Add-Member -NotePropertyMembers @{ "WSLIntegrations" = @{} }
  }
  $settings.WSLIntegrations[$script:UbuntuDistroName] = $true
  ($settings | ConvertTo-Json -Depth 5) | Set-Content -Path $settingsPath
  Write-Host "Docker Desktop settings updated for WSL2 + Ubuntu integration. Restart Docker Desktop to apply."
}

function Invoke-WSLCommand {
  param(
    [Parameter(Mandatory=$true)][string]$Command
  )
  Write-Host "WSL> $Command"
  & wsl.exe -d $script:UbuntuDistroName -- bash -lc "$Command"
  if ($LASTEXITCODE -ne 0) {
    throw "Command failed: $Command"
  }
}

function Bootstrap-Ubuntu {
  Write-Host "Updating Ubuntu packages..."
  Invoke-WSLCommand "sudo apt update"
  Invoke-WSLCommand "sudo apt upgrade -y"
  Invoke-WSLCommand "sudo apt install -y build-essential git curl unzip python3 python3-pip python3-venv ca-certificates apt-transport-https gnupg software-properties-common pipx"
  Invoke-WSLCommand "pipx ensurepath"
  Invoke-WSLCommand "pipx install ansible-core"
  Invoke-WSLCommand "pipx inject ansible-core ansible-lint"
  Invoke-WSLCommand "curl -fsSL https://apt.releases.hashicorp.com/gpg | gpg --dearmor | sudo tee /usr/share/keyrings/hashicorp-archive-keyring.gpg >/dev/null"
  Invoke-WSLCommand "echo \"deb [signed-by=/usr/share/keyrings/hashicorp-archive-keyring.gpg] https://apt.releases.hashicorp.com \$(lsb_release -cs) main\" | sudo tee /etc/apt/sources.list.d/hashicorp.list >/dev/null"
  Invoke-WSLCommand "sudo apt update"
  Invoke-WSLCommand "sudo apt install -y terraform"
  Invoke-WSLCommand "sudo usermod -aG docker \$USER"

  $kubectlVersion = 'v1.29.4'
  Invoke-WSLCommand "curl -L https://dl.k8s.io/release/$kubectlVersion/bin/linux/amd64/kubectl -o /tmp/kubectl"
  Invoke-WSLCommand "sudo install -o root -g root -m 0755 /tmp/kubectl /usr/local/bin/kubectl"
  Invoke-WSLCommand "rm /tmp/kubectl"

  $kindVersion = 'v0.22.0'
  Invoke-WSLCommand "curl -Lo /tmp/kind https://kind.sigs.k8s.io/dl/$kindVersion/kind-linux-amd64"
  Invoke-WSLCommand "sudo install -o root -g root -m 0755 /tmp/kind /usr/local/bin/kind"
  Invoke-WSLCommand "rm /tmp/kind"

  Invoke-WSLCommand "curl https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash"

  Write-Host "Ubuntu toolchain bootstrap complete. Open a new WSL shell so pipx path updates take effect."
}

# Main flow
Assert-Administrator

$script:RebootRequired = $false
Enable-WindowsFeatureIfNeeded -FeatureName 'Microsoft-Windows-Subsystem-Linux'
Enable-WindowsFeatureIfNeeded -FeatureName 'VirtualMachinePlatform'

Ensure-WSLDefaultVersion2

Ensure-UbuntuDistro

if ($script:RebootRequired) {
  Write-Warning "One or more Windows features were just enabled. Reboot required before continuing."
  exit 0
}

Install-DockerDesktop
Update-DockerSettings
Bootstrap-Ubuntu

Write-Host "All tasks completed. Launch Docker Desktop, ensure $($script:UbuntuDisplayName) integration is enabled, then from WSL run 'kind create cluster --name autoscaler-dev' to start experimenting."

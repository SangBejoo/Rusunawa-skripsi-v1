# Docker Management Script for Rusunawa
# This script ensures you're running Docker commands from the correct directory

param(
    [Parameter(Mandatory=$true)]
    [ValidateSet("up", "down", "build", "logs", "ps", "restart")]
    [string]$Action,
    
    [switch]$Build,
    [switch]$Detach,
    [switch]$NoCache,
    [string]$Service = ""
)

Write-Host "🐳 Rusunawa Docker Management" -ForegroundColor Blue
Write-Host "============================" -ForegroundColor Blue

# Ensure we're in the correct directory
$originalLocation = Get-Location
$scriptPath = Split-Path -Parent $MyInvocation.MyCommand.Path
$rootPath = Split-Path -Parent $scriptPath

# Change to deployment directory
Set-Location "$rootPath\deployment"

Write-Host "📁 Working directory: $(Get-Location)" -ForegroundColor Cyan

# Verify required files exist
if (-not (Test-Path "docker-compose.yaml")) {
    Write-Host "❌ docker-compose.yaml not found!" -ForegroundColor Red
    Set-Location $originalLocation
    exit 1
}

if (-not (Test-Path "../.env")) {
    Write-Host "❌ .env file not found in parent directory!" -ForegroundColor Red
    Set-Location $originalLocation
    exit 1
}

Write-Host "✅ Configuration files found" -ForegroundColor Green

# Build command based on action
$command = "docker compose"

switch ($Action) {
    "up" {
        $command += " up"
        if ($Build) { $command += " --build" }
        if ($Detach) { $command += " -d" }
        if ($Service) { $command += " $Service" }
        Write-Host "🚀 Starting services..." -ForegroundColor Green
    }
    "down" {
        $command += " down"
        Write-Host "🛑 Stopping services..." -ForegroundColor Yellow
    }
    "build" {
        $command += " build"
        if ($NoCache) { $command += " --no-cache" }
        if ($Service) { $command += " $Service" }
        Write-Host "🔨 Building services..." -ForegroundColor Blue
    }
    "logs" {
        $command += " logs"
        if ($Service) { $command += " $Service" } else { $command += " -f" }
        Write-Host "📋 Viewing logs..." -ForegroundColor Cyan
    }
    "ps" {
        $command += " ps"
        Write-Host "📊 Listing services..." -ForegroundColor Cyan
    }
    "restart" {
        $command += " restart"
        if ($Service) { $command += " $Service" }
        Write-Host "🔄 Restarting services..." -ForegroundColor Yellow
    }
}

Write-Host "📟 Executing: $command" -ForegroundColor Gray

# Execute the command
try {
    Invoke-Expression $command
    $exitCode = $LASTEXITCODE
} catch {
    Write-Host "❌ Command failed: $_" -ForegroundColor Red
    $exitCode = 1
} finally {
    # Return to original directory
    Set-Location $originalLocation
}

if ($exitCode -eq 0) {
    Write-Host "✅ Command completed successfully" -ForegroundColor Green
} else {
    Write-Host "❌ Command failed with exit code: $exitCode" -ForegroundColor Red
}

exit $exitCode

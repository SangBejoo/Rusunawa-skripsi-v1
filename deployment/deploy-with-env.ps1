#!/usr/bin/env pwsh

# Deploy script that uses .env file
param(
    [string]$Action = "up",
    [switch]$Build = $false,
    [switch]$Detach = $true
)

# Function to load environment variables from .env file
function Load-EnvFile {
    param([string]$FilePath)
    
    if (Test-Path $FilePath) {
        Write-Host "Loading environment variables from $FilePath" -ForegroundColor Green
        Get-Content $FilePath | ForEach-Object {
            if ($_ -match '^([^#][^=]+)=(.*)$') {
                $name = $matches[1].Trim()
                $value = $matches[2].Trim()
                # Remove quotes if present
                $value = $value.Trim('"').Trim("'")
                [Environment]::SetEnvironmentVariable($name, $value, "Process")
                Write-Host "  $name = $value" -ForegroundColor Gray
            }
        }
    } else {
        Write-Warning ".env file not found at $FilePath"
    }
}

# Change to script directory
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$ProjectRoot = Split-Path -Parent $ScriptDir
Set-Location $ScriptDir

Write-Host "=== Rusunawa Docker Deployment ===" -ForegroundColor Cyan
Write-Host "Project Root: $ProjectRoot" -ForegroundColor Yellow
Write-Host "Deployment Dir: $ScriptDir" -ForegroundColor Yellow

# Load environment variables from .env file
$EnvFile = Join-Path $ProjectRoot ".env"
Load-EnvFile -FilePath $EnvFile

# Validate required environment variables
$RequiredVars = @(
    "MIDTRANS_SERVER_KEY",
    "MIDTRANS_CLIENT_KEY", 
    "MIDTRANS_ENVIRONMENT"
)

$MissingVars = @()
foreach ($var in $RequiredVars) {
    if (-not [Environment]::GetEnvironmentVariable($var)) {
        $MissingVars += $var
    }
}

if ($MissingVars.Count -gt 0) {
    Write-Error "Missing required environment variables: $($MissingVars -join ', ')"
    Write-Host "Please check your .env file" -ForegroundColor Red
    exit 1
}

# Build docker compose command
$DockerComposeCmd = @("docker-compose")

# Add build flag if requested
if ($Build) {
    $DockerComposeCmd += "--build"
}

# Add the action
$DockerComposeCmd += $Action

# Add detach flag for up command
if ($Action -eq "up" -and $Detach) {
    $DockerComposeCmd += "-d"
}

Write-Host "Executing: $($DockerComposeCmd -join ' ')" -ForegroundColor Green

try {
    # Execute docker-compose command
    & $DockerComposeCmd[0] $DockerComposeCmd[1..$DockerComposeCmd.Length]
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✅ Docker deployment successful!" -ForegroundColor Green
        
        if ($Action -eq "up") {
            Write-Host "`n=== Service Information ===" -ForegroundColor Cyan
            Write-Host "🌐 API Server: http://localhost:8001" -ForegroundColor Yellow
            Write-Host "🔌 gRPC Server: localhost:50051" -ForegroundColor Yellow
            Write-Host "🐘 PostgreSQL: localhost:5432" -ForegroundColor Yellow
            Write-Host "   - Database: postgres" -ForegroundColor Gray
            Write-Host "   - Username: postgres" -ForegroundColor Gray
            Write-Host "   - Password: postgres" -ForegroundColor Gray
            
            Write-Host "`n=== Midtrans Configuration ===" -ForegroundColor Cyan
            $midtransEnv = [Environment]::GetEnvironmentVariable("MIDTRANS_ENVIRONMENT")
            Write-Host "🏦 Environment: $midtransEnv" -ForegroundColor Yellow
            Write-Host "🔑 Server Key: $([Environment]::GetEnvironmentVariable("MIDTRANS_SERVER_KEY"))" -ForegroundColor Yellow
            
            Write-Host "`n=== Useful Commands ===" -ForegroundColor Cyan
            Write-Host "📋 View logs: docker-compose logs -f" -ForegroundColor Gray
            Write-Host "⏹️  Stop services: .\deploy-with-env.ps1 -Action down" -ForegroundColor Gray
            Write-Host "🔄 Restart: .\deploy-with-env.ps1 -Action restart" -ForegroundColor Gray
            Write-Host "🏗️  Rebuild: .\deploy-with-env.ps1 -Action up -Build" -ForegroundColor Gray
        }
    } else {
        Write-Error "❌ Docker deployment failed!"
        exit $LASTEXITCODE
    }
} catch {
    Write-Error "❌ Error executing docker-compose: $_"
    exit 1
}

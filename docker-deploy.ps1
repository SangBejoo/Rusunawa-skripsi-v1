# Docker Deployment Script for Rusunawa

Write-Host "=== Rusunawa Docker Deployment ===" -ForegroundColor Green

# Function to check if Docker is running
function Test-DockerRunning {
    try {
        docker version *>$null
        return $true
    }
    catch {
        return $false
    }
}

# Function to display help
function Show-Help {
    Write-Host "Usage: .\docker-deploy.ps1 [command]" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "Commands:" -ForegroundColor Cyan
    Write-Host "  up       - Start all services"
    Write-Host "  down     - Stop all services"
    Write-Host "  build    - Build the application image"
    Write-Host "  rebuild  - Build and start services"
    Write-Host "  logs     - Show application logs"
    Write-Host "  clean    - Remove all containers and images"
    Write-Host "  status   - Show service status"
    Write-Host "  help     - Show this help message"
}

# Check if Docker is running
if (-not (Test-DockerRunning)) {
    Write-Host "❌ Docker is not running. Please start Docker Desktop first." -ForegroundColor Red
    exit 1
}

# Get command parameter
$command = $args[0]

# Change to deployment directory
$deploymentDir = Join-Path $PSScriptRoot "deployment"
Set-Location $deploymentDir

switch ($command) {
    "up" {
        Write-Host "🚀 Starting Rusunawa services..." -ForegroundColor Blue
        docker-compose up -d
        Write-Host "✅ Services started successfully!" -ForegroundColor Green
        Write-Host "API available at: http://localhost:8001" -ForegroundColor Cyan
        Write-Host "gRPC available at: localhost:50051" -ForegroundColor Cyan
    }
    
    "down" {
        Write-Host "🛑 Stopping Rusunawa services..." -ForegroundColor Yellow
        docker-compose down
        Write-Host "✅ Services stopped successfully!" -ForegroundColor Green
    }
    
    "build" {
        Write-Host "🔨 Building Rusunawa application..." -ForegroundColor Blue
        docker-compose build app
        Write-Host "✅ Build completed successfully!" -ForegroundColor Green
    }
    
    "rebuild" {
        Write-Host "🔄 Rebuilding and starting services..." -ForegroundColor Blue
        docker-compose down
        docker-compose build app
        docker-compose up -d
        Write-Host "✅ Services rebuilt and started successfully!" -ForegroundColor Green
        Write-Host "API available at: http://localhost:8001" -ForegroundColor Cyan
    }
    
    "logs" {
        Write-Host "📋 Showing application logs..." -ForegroundColor Blue
        docker-compose logs -f app
    }
    
    "clean" {
        Write-Host "🧹 Cleaning up Docker resources..." -ForegroundColor Yellow
        docker-compose down -v
        docker-compose down --rmi all
        docker system prune -f
        Write-Host "✅ Cleanup completed!" -ForegroundColor Green
    }
    
    "status" {
        Write-Host "📊 Service Status:" -ForegroundColor Blue
        docker-compose ps
    }
    
    "help" {
        Show-Help
    }
    
    default {
        if ([string]::IsNullOrEmpty($command)) {
            Show-Help
        } else {
            Write-Host "❌ Unknown command: $command" -ForegroundColor Red
            Show-Help
        }
    }
}

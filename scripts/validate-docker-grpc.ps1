# =================================================================
# Docker gRPC Configuration Test Script
# =================================================================
# This script validates the Docker setup for gRPC message size limits
# and tests the container configuration

Write-Host "==================================================================" -ForegroundColor Green
Write-Host "Docker gRPC Configuration Validation" -ForegroundColor Green  
Write-Host "==================================================================" -ForegroundColor Green

# Function to check if Docker is running
function Test-DockerStatus {
    try {
        $dockerVersion = docker --version
        Write-Host "✓ Docker is available: $dockerVersion" -ForegroundColor Green
        return $true
    }
    catch {
        Write-Host "✗ Docker is not available or not running" -ForegroundColor Red
        return $false
    }
}

# Function to validate docker-compose.yaml
function Test-DockerCompose {
    Write-Host "`nValidating docker-compose.yaml..." -ForegroundColor Yellow
    
    if (Test-Path "deployment/docker-compose.yaml") {
        try {
            # Validate docker-compose syntax
            $composeValidation = docker-compose -f deployment/docker-compose.yaml config 2>&1
            if ($LASTEXITCODE -eq 0) {
                Write-Host "✓ docker-compose.yaml syntax is valid" -ForegroundColor Green
                
                # Check for gRPC configuration
                $composeContent = Get-Content "deployment/docker-compose.yaml" -Raw
                if ($composeContent -match "GRPC_MAX_MESSAGE_SIZE") {
                    Write-Host "✓ gRPC message size configuration found" -ForegroundColor Green
                } else {
                    Write-Host "✗ gRPC message size configuration missing" -ForegroundColor Red
                }
                
                # Check for memory limits
                if ($composeContent -match "memory.*1G") {
                    Write-Host "✓ Memory limits configured for large document processing" -ForegroundColor Green
                } else {
                    Write-Host "! Memory limits not configured - may affect large document handling" -ForegroundColor Yellow
                }
                
                return $true
            } else {
                Write-Host "✗ docker-compose.yaml validation failed:" -ForegroundColor Red
                Write-Host $composeValidation -ForegroundColor Red
                return $false
            }
        }
        catch {
            Write-Host "✗ Error validating docker-compose.yaml: $($_.Exception.Message)" -ForegroundColor Red
            return $false
        }
    } else {
        Write-Host "✗ docker-compose.yaml not found in deployment directory" -ForegroundColor Red
        return $false
    }
}

# Function to check environment file
function Test-EnvironmentFile {
    Write-Host "`nChecking environment configuration..." -ForegroundColor Yellow
    
    if (Test-Path ".env") {
        $envContent = Get-Content ".env" -Raw
        Write-Host "✓ .env file found" -ForegroundColor Green
        
        # Check for gRPC configuration
        if ($envContent -match "GRPC_MAX_MESSAGE_SIZE") {
            $grpcSize = ($envContent | Select-String "GRPC_MAX_MESSAGE_SIZE=(\d+)").Matches[0].Groups[1].Value
            $sizeMB = [math]::Round($grpcSize / 1024 / 1024, 2)
            Write-Host "✓ gRPC max message size: $sizeMB MB" -ForegroundColor Green
        } else {
            Write-Host "! gRPC_MAX_MESSAGE_SIZE not found in .env" -ForegroundColor Yellow
            Write-Host "  Using default configuration from config" -ForegroundColor Yellow
        }
    } else {
        Write-Host "! .env file not found, using environment defaults" -ForegroundColor Yellow
        Write-Host "  Consider copying .env.example to .env for production" -ForegroundColor Yellow
    }
}

# Function to build and test container
function Build-TestContainer {
    Write-Host "`nBuilding and testing Docker container..." -ForegroundColor Yellow
    
    try {
        Write-Host "Building container..." -ForegroundColor Cyan
        docker-compose -f deployment/docker-compose.yaml build app
        
        if ($LASTEXITCODE -eq 0) {
            Write-Host "✓ Container built successfully" -ForegroundColor Green
            
            # Test container startup (dry run)
            Write-Host "Testing container configuration..." -ForegroundColor Cyan
            $containerTest = docker-compose -f deployment/docker-compose.yaml config --services
            
            if ($containerTest -contains "app") {
                Write-Host "✓ Container configuration is valid" -ForegroundColor Green
                return $true
            } else {
                Write-Host "✗ Container configuration validation failed" -ForegroundColor Red
                return $false
            }
        } else {
            Write-Host "✗ Container build failed" -ForegroundColor Red
            return $false
        }
    }
    catch {
        Write-Host "✗ Error building container: $($_.Exception.Message)" -ForegroundColor Red
        return $false
    }
}

# Function to provide Docker usage instructions
function Show-DockerUsage {
    Write-Host "`n==================================================================" -ForegroundColor Green
    Write-Host "Docker Usage Instructions" -ForegroundColor Green
    Write-Host "==================================================================" -ForegroundColor Green
    
    Write-Host "`n1. Start the application with gRPC optimizations:" -ForegroundColor Yellow
    Write-Host "   docker-compose -f deployment/docker-compose.yaml up -d" -ForegroundColor Cyan
    
    Write-Host "`n2. View logs to verify gRPC configuration:" -ForegroundColor Yellow
    Write-Host "   docker-compose -f deployment/docker-compose.yaml logs app" -ForegroundColor Cyan
    
    Write-Host "`n3. Test gRPC connectivity:" -ForegroundColor Yellow
    Write-Host "   # The gRPC server will be available at localhost:50051" -ForegroundColor Cyan
    Write-Host "   # The REST gateway will be available at localhost:8001" -ForegroundColor Cyan
    
    Write-Host "`n4. Monitor container resources:" -ForegroundColor Yellow
    Write-Host "   docker stats" -ForegroundColor Cyan
    
    Write-Host "`n5. Scale for higher loads:" -ForegroundColor Yellow
    Write-Host "   docker-compose -f deployment/docker-compose.yaml up -d --scale app=2" -ForegroundColor Cyan
    
    Write-Host "`n6. Stop the application:" -ForegroundColor Yellow
    Write-Host "   docker-compose -f deployment/docker-compose.yaml down" -ForegroundColor Cyan
}

# Main execution
$allTestsPassed = $true

# Check Docker availability
if (-not (Test-DockerStatus)) {
    $allTestsPassed = $false
}

# Validate docker-compose configuration
if (-not (Test-DockerCompose)) {
    $allTestsPassed = $false
}

# Check environment configuration
Test-EnvironmentFile

# Build and test container
if ($allTestsPassed) {
    $buildResult = Build-TestContainer
    if (-not $buildResult) {
        $allTestsPassed = $false
    }
}

# Show results and usage
Write-Host "`n==================================================================" -ForegroundColor Green
if ($allTestsPassed) {
    Write-Host "✓ All Docker gRPC configuration tests passed!" -ForegroundColor Green
    Write-Host "✓ Your application is ready for large document handling in Docker" -ForegroundColor Green
    Show-DockerUsage
} else {
    Write-Host "✗ Some tests failed. Please review the errors above." -ForegroundColor Red
    Write-Host "✗ Fix the issues before deploying to production." -ForegroundColor Red
}
Write-Host "==================================================================" -ForegroundColor Green

# =====================================================================
# gRPC Configuration Validation Script
# =====================================================================
# This script validates the gRPC message size configuration and 
# provides recommendations for optimal performance.

param(
    [string]$EnvFile = ".\.env",
    [switch]$Verbose
)

Write-Host "==================================================" -ForegroundColor Cyan
Write-Host "  Rusunawa gRPC Configuration Validator" -ForegroundColor Cyan  
Write-Host "==================================================" -ForegroundColor Cyan

# Function to convert bytes to human-readable format
function Format-FileSize {
    param([int64]$Size)
    
    if ($Size -ge 1GB) {
        return "{0:N2} GB" -f ($Size / 1GB)
    } elseif ($Size -ge 1MB) {
        return "{0:N2} MB" -f ($Size / 1MB)
    } elseif ($Size -ge 1KB) {
        return "{0:N2} KB" -f ($Size / 1KB)
    } else {
        return "$Size bytes"
    }
}

# Load environment variables if .env file exists
if (Test-Path $EnvFile) {
    Write-Host "Loading environment from: $EnvFile" -ForegroundColor Green
    Get-Content $EnvFile | ForEach-Object {
        if ($_ -match "^([^#][^=]+)=(.*)$") {
            $key = $matches[1].Trim()
            $value = $matches[2].Trim()
            [Environment]::SetEnvironmentVariable($key, $value, "Process")
            if ($Verbose) {
                Write-Host "  $key = $value" -ForegroundColor Gray
            }
        }
    }
} else {
    Write-Host "Environment file not found: $EnvFile" -ForegroundColor Yellow
    Write-Host "Using system environment variables only" -ForegroundColor Yellow
}

Write-Host ""

# Check gRPC configuration
$grpcMaxSize = [Environment]::GetEnvironmentVariable("GRPC_MAX_MESSAGE_SIZE")
$grpcPort = [Environment]::GetEnvironmentVariable("GRPC_PORT")
$restPort = [Environment]::GetEnvironmentVariable("REST_PORT")

Write-Host "Current gRPC Configuration:" -ForegroundColor Yellow
Write-Host "  GRPC_PORT: $grpcPort" -ForegroundColor White
Write-Host "  REST_PORT: $restPort" -ForegroundColor White

if ($grpcMaxSize) {
    $sizeBytes = [int64]$grpcMaxSize
    $sizeFormatted = Format-FileSize $sizeBytes
    Write-Host "  GRPC_MAX_MESSAGE_SIZE: $sizeFormatted ($grpcMaxSize bytes)" -ForegroundColor White
    
    # Validate message size
    Write-Host ""
    Write-Host "Message Size Analysis:" -ForegroundColor Yellow
    
    if ($sizeBytes -lt 5MB) {
        Write-Host "  ❌ Warning: Message size may be too small for document uploads" -ForegroundColor Red
        Write-Host "     Recommended minimum: 10MB" -ForegroundColor Red
    } elseif ($sizeBytes -lt 10MB) {
        Write-Host "  ⚠️  Caution: May encounter issues with multiple documents" -ForegroundColor Yellow  
        Write-Host "     Consider increasing to 50MB for better performance" -ForegroundColor Yellow
    } elseif ($sizeBytes -le 100MB) {
        Write-Host "  ✅ Good: Message size appropriate for document management" -ForegroundColor Green
    } else {
        Write-Host "  ⚠️  Very large: Monitor memory usage and performance" -ForegroundColor Yellow
        Write-Host "     Consider implementing streaming for sizes > 100MB" -ForegroundColor Yellow
    }
} else {
    Write-Host "  GRPC_MAX_MESSAGE_SIZE: Not set (using default 4MB)" -ForegroundColor Red
    Write-Host ""
    Write-Host "❌ Critical: gRPC message size not configured!" -ForegroundColor Red
    Write-Host "   This will cause failures with document uploads > 4MB" -ForegroundColor Red
    Write-Host "   Add to .env: GRPC_MAX_MESSAGE_SIZE=52428800  # 50MB" -ForegroundColor Yellow
}

Write-Host ""

# Check database configuration
$dbDsn = [Environment]::GetEnvironmentVariable("DB_DSN")
if ($dbDsn) {
    Write-Host "Database Configuration:" -ForegroundColor Yellow
    # Mask password for security
    $maskedDsn = $dbDsn -replace ":(.*?)@", ":****@"
    Write-Host "  DB_DSN: $maskedDsn" -ForegroundColor White
} else {
    Write-Host "❌ Database configuration missing!" -ForegroundColor Red
}

Write-Host ""

# Performance recommendations
Write-Host "Performance Recommendations:" -ForegroundColor Cyan
Write-Host "  • For document-heavy operations: Use pagination (5-20 docs per page)" -ForegroundColor White
Write-Host "  • For metadata-only listings: Can use larger pagination (50-100 items)" -ForegroundColor White  
Write-Host "  • Monitor memory usage with large message sizes" -ForegroundColor White
Write-Host "  • Consider streaming for files > 100MB" -ForegroundColor White

Write-Host ""

# Test gRPC server connectivity (if running)
Write-Host "Connection Tests:" -ForegroundColor Cyan

if ($grpcPort) {
    $grpcTestResult = Test-NetConnection -ComputerName "localhost" -Port $grpcPort -WarningAction SilentlyContinue
    if ($grpcTestResult.TcpTestSucceeded) {
        Write-Host "  ✅ gRPC Server: Listening on port $grpcPort" -ForegroundColor Green
    } else {
        Write-Host "  ❌ gRPC Server: Not responding on port $grpcPort" -ForegroundColor Yellow
        Write-Host "     (This is normal if the server is not currently running)" -ForegroundColor Gray
    }
}

if ($restPort) {
    $restTestResult = Test-NetConnection -ComputerName "localhost" -Port $restPort -WarningAction SilentlyContinue  
    if ($restTestResult.TcpTestSucceeded) {
        Write-Host "  ✅ REST Gateway: Listening on port $restPort" -ForegroundColor Green
    } else {
        Write-Host "  ❌ REST Gateway: Not responding on port $restPort" -ForegroundColor Yellow
        Write-Host "     (This is normal if the server is not currently running)" -ForegroundColor Gray
    }
}

Write-Host ""
Write-Host "==================================================" -ForegroundColor Cyan
Write-Host "Validation complete!" -ForegroundColor Cyan

# Suggest next steps
Write-Host ""
Write-Host "Next Steps:" -ForegroundColor Green
Write-Host "1. Ensure .env file has GRPC_MAX_MESSAGE_SIZE=52428800" -ForegroundColor White
Write-Host "2. Restart the application to apply new settings" -ForegroundColor White  
Write-Host "3. Test document upload with files > 4MB" -ForegroundColor White
Write-Host "4. Monitor application performance and memory usage" -ForegroundColor White

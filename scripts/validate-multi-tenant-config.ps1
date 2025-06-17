# =====================================================================
# Multi-Tenant Performance Validation Script
# =====================================================================
# This script validates the multi-tenant gRPC configuration and 
# simulates concurrent tenant access patterns.

param(
    [string]$EnvFile = ".\.env",
    [int]$SimulatedUsers = 30,
    [switch]$DetailedAnalysis,
    [switch]$RunLoadTest
)

Write-Host "================================================================" -ForegroundColor Cyan
Write-Host "  Rusunawa Multi-Tenant Performance Validator" -ForegroundColor Cyan  
Write-Host "================================================================" -ForegroundColor Cyan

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
        }
    }
} else {
    Write-Host "Environment file not found: $EnvFile" -ForegroundColor Yellow
}

Write-Host ""

# Multi-Tenant Configuration Analysis
Write-Host "Multi-Tenant Configuration Analysis:" -ForegroundColor Yellow
Write-Host "=====================================" -ForegroundColor Yellow

$grpcMaxSize = [Environment]::GetEnvironmentVariable("GRPC_MAX_MESSAGE_SIZE")
$maxConcurrentUsers = [Environment]::GetEnvironmentVariable("GRPC_MAX_CONCURRENT_USERS")
$dbPoolSize = [Environment]::GetEnvironmentVariable("DB_CONNECTION_POOL_SIZE")
$paginationLimit = [Environment]::GetEnvironmentVariable("PAGINATION_MAX_LIMIT")

if ($grpcMaxSize) {
    $sizeBytes = [int64]$grpcMaxSize
    $sizeFormatted = Format-FileSize $sizeBytes
    Write-Host "  Message Size: $sizeFormatted ($grpcMaxSize bytes)" -ForegroundColor White
    
    # Calculate memory usage for concurrent users
    $memoryPerUser = $sizeBytes
    $totalMemoryMB = ($memoryPerUser * $SimulatedUsers) / 1MB
    
    Write-Host "  Simulated Users: $SimulatedUsers" -ForegroundColor White
    Write-Host "  Peak Memory Usage: {0:N2} MB" -f $totalMemoryMB -ForegroundColor White
    
    # Memory safety analysis
    if ($totalMemoryMB -lt 500) {
        Write-Host "  ✅ Memory Usage: SAFE - Well within container limits" -ForegroundColor Green
    } elseif ($totalMemoryMB -lt 800) {
        Write-Host "  ⚠️  Memory Usage: CAUTION - Monitor closely" -ForegroundColor Yellow
    } else {
        Write-Host "  ❌ Memory Usage: DANGEROUS - Risk of OOM" -ForegroundColor Red
    }
} else {
    Write-Host "  ❌ GRPC_MAX_MESSAGE_SIZE not configured!" -ForegroundColor Red
}

if ($maxConcurrentUsers) {
    Write-Host "  Max Concurrent Users: $maxConcurrentUsers" -ForegroundColor White
    if ([int]$maxConcurrentUsers -ge $SimulatedUsers) {
        Write-Host "  ✅ Concurrency: Configured for target load" -ForegroundColor Green
    } else {
        Write-Host "  ⚠️  Concurrency: May need to increase limit" -ForegroundColor Yellow
    }
} else {
    Write-Host "  ⚠️  Max concurrent users not configured" -ForegroundColor Yellow
}

if ($dbPoolSize) {
    Write-Host "  DB Connection Pool: $dbPoolSize connections" -ForegroundColor White
    $poolUtilization = ($SimulatedUsers / [int]$dbPoolSize) * 100
    if ($poolUtilization -lt 80) {
        Write-Host "  ✅ DB Pool: Sufficient ({0:N1}% utilization)" -f $poolUtilization -ForegroundColor Green
    } else {
        Write-Host "  ⚠️  DB Pool: High utilization ({0:N1}%)" -f $poolUtilization -ForegroundColor Yellow
    }
} else {
    Write-Host "  ⚠️  Database pool size not configured" -ForegroundColor Yellow
}

if ($paginationLimit) {
    Write-Host "  Pagination Limit: $paginationLimit documents/request" -ForegroundColor White
    if ([int]$paginationLimit -le 5) {
        Write-Host "  ✅ Pagination: Optimized for concurrent access" -ForegroundColor Green
    } else {
        Write-Host "  ⚠️  Pagination: Consider reducing for better performance" -ForegroundColor Yellow
    }
} else {
    Write-Host "  ⚠️  Pagination limit not configured" -ForegroundColor Yellow
}

Write-Host ""

# Docker Resource Analysis
Write-Host "Docker Resource Analysis:" -ForegroundColor Yellow
Write-Host "========================" -ForegroundColor Yellow

$dockerComposeFile = ".\deployment\docker-compose.yaml"
if (Test-Path $dockerComposeFile) {
    $dockerContent = Get-Content $dockerComposeFile -Raw
    
    if ($dockerContent -match "memory:\s*(\d+)([GM])") {
        $memoryValue = [int]$matches[1]
        $memoryUnit = $matches[2]
        
        $memoryMB = if ($memoryUnit -eq "G") { $memoryValue * 1024 } else { $memoryValue }
        
        Write-Host "  Container Memory Limit: $memoryValue$memoryUnit ($memoryMB MB)" -ForegroundColor White
        
        if ($memoryMB -ge 1024) {
            Write-Host "  ✅ Container Memory: Sufficient for multi-tenant load" -ForegroundColor Green
        } else {
            Write-Host "  ⚠️  Container Memory: May need increase for high load" -ForegroundColor Yellow
        }
        
        # Calculate memory safety margin
        if ($grpcMaxSize) {
            $safetyMargin = (($memoryMB * 0.8) / $totalMemoryMB) * 100
            Write-Host "  Safety Margin: {0:N1}% (recommended >200%)" -f $safetyMargin -ForegroundColor Gray
        }
    }
      if ($dockerContent -match "cpus:\s*'(\d+\.?\d*)'") {
        $cpuLimit = [decimal]$matches[1]
        Write-Host "  Container CPU Limit: $cpuLimit cores" -ForegroundColor White
        
        if ($cpuLimit -ge 2) {
            Write-Host "  ✅ CPU Resources: Good for concurrent processing" -ForegroundColor Green
        } else {
            Write-Host "  ⚠️  CPU Resources: Consider increasing for better performance" -ForegroundColor Yellow
        }
    }
} else {
    Write-Host "  ⚠️  Docker compose file not found" -ForegroundColor Yellow
}

Write-Host ""

# Performance Projections
Write-Host "Performance Projections:" -ForegroundColor Yellow
Write-Host "=======================" -ForegroundColor Yellow

if ($grpcMaxSize) {
    $avgResponseTime = 200 + ($SimulatedUsers * 5)  # Base 200ms + 5ms per user
    $throughputRPS = [math]::Floor(1000 / ($avgResponseTime / $SimulatedUsers))
    
    Write-Host "  Estimated Response Time: ${avgResponseTime}ms" -ForegroundColor White
    Write-Host "  Estimated Throughput: $throughputRPS requests/second" -ForegroundColor White
    
    if ($avgResponseTime -lt 500) {
        Write-Host "  ✅ Performance: Expected to be responsive" -ForegroundColor Green
    } elseif ($avgResponseTime -lt 1000) {
        Write-Host "  ⚠️  Performance: May experience some latency" -ForegroundColor Yellow
    } else {
        Write-Host "  ❌ Performance: Likely to be slow under load" -ForegroundColor Red
    }
}

Write-Host ""

# Load Testing Simulation (if requested)
if ($RunLoadTest) {
    Write-Host "Simulated Load Testing:" -ForegroundColor Cyan
    Write-Host "======================" -ForegroundColor Cyan
    
    Write-Host "  Simulating $SimulatedUsers concurrent tenant requests..." -ForegroundColor Gray
    
    # Simulate concurrent requests
    $jobs = @()
    for ($i = 1; $i -le $SimulatedUsers; $i++) {
        $job = Start-Job -ScriptBlock {
            param($tenantId, $grpcPort)
            
            $startTime = Get-Date
            try {
                # Simulate gRPC call (using REST endpoint as proxy)
                $response = Invoke-WebRequest -Uri "http://localhost:8001/health" -TimeoutSec 5 -ErrorAction Stop
                $success = $true
            } catch {
                $success = $false
            }
            $endTime = Get-Date
            $duration = ($endTime - $startTime).TotalMilliseconds
            
            return @{
                TenantId = $tenantId
                Success = $success
                Duration = $duration
            }
        } -ArgumentList $i, (Get-EnvValue "REST_PORT" 8001)
        
        $jobs += $job
        Start-Sleep -Milliseconds 50  # Stagger requests
    }
    
    # Wait for all jobs and collect results
    $results = $jobs | Wait-Job | Receive-Job
    $jobs | Remove-Job
    
    $successCount = ($results | Where-Object { $_.Success }).Count
    $avgDuration = ($results | Measure-Object -Property Duration -Average).Average
    $maxDuration = ($results | Measure-Object -Property Duration -Maximum).Maximum
    
    Write-Host "  Load Test Results:" -ForegroundColor White
    Write-Host "    Successful Requests: $successCount/$SimulatedUsers ({0:N1}%)" -f (($successCount/$SimulatedUsers)*100) -ForegroundColor White
    Write-Host "    Average Response Time: {0:N0}ms" -f $avgDuration -ForegroundColor White
    Write-Host "    Maximum Response Time: {0:N0}ms" -f $maxDuration -ForegroundColor White
    
    if ($successCount -eq $SimulatedUsers -and $avgDuration -lt 1000) {
        Write-Host "  ✅ Load Test: System handles concurrent load well" -ForegroundColor Green
    } elseif ($successCount -ge ($SimulatedUsers * 0.9)) {
        Write-Host "  ⚠️  Load Test: Some performance degradation under load" -ForegroundColor Yellow
    } else {
        Write-Host "  ❌ Load Test: System struggles with concurrent load" -ForegroundColor Red
    }
}

Write-Host ""

# Recommendations
Write-Host "Recommendations:" -ForegroundColor Green
Write-Host "===============" -ForegroundColor Green

if ($grpcMaxSize -and ([int64]$grpcMaxSize -gt 10MB)) {
    Write-Host "1. Consider reducing GRPC_MAX_MESSAGE_SIZE to 10MB for better concurrency" -ForegroundColor White
}

if (-not $maxConcurrentUsers) {
    Write-Host "2. Set GRPC_MAX_CONCURRENT_USERS=50 in environment" -ForegroundColor White
}

if (-not $dbPoolSize) {
    Write-Host "3. Configure DB_CONNECTION_POOL_SIZE=20 for database optimization" -ForegroundColor White
}

Write-Host "4. Monitor memory usage in production" -ForegroundColor White
Write-Host "5. Implement horizontal scaling for >50 concurrent users" -ForegroundColor White
Write-Host "6. Consider Redis caching for frequently accessed documents" -ForegroundColor White

Write-Host ""
Write-Host "================================================================" -ForegroundColor Cyan
Write-Host "Multi-tenant validation complete!" -ForegroundColor Cyan

# Helper function
function Get-EnvValue {
    param($varName, $default)
    $value = [Environment]::GetEnvironmentVariable($varName)
    return if ($value) { $value } else { $default }
}

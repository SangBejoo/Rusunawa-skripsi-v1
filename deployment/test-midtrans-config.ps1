#!/usr/bin/env pwsh

# Test Midtrans connection using .env configuration
param(
    [switch]$Detailed = $false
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
            }
        }
    } else {
        Write-Warning ".env file not found at $FilePath"
        return $false
    }
    return $true
}

# Change to script directory
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$ProjectRoot = Split-Path -Parent $ScriptDir

Write-Host "=== Midtrans Configuration Test ===" -ForegroundColor Cyan

# Load environment variables
$EnvFile = Join-Path $ProjectRoot ".env"
if (-not (Load-EnvFile -FilePath $EnvFile)) {
    exit 1
}

# Get Midtrans configuration
$ServerKey = [Environment]::GetEnvironmentVariable("MIDTRANS_SERVER_KEY")
$ClientKey = [Environment]::GetEnvironmentVariable("MIDTRANS_CLIENT_KEY")
$MerchantId = [Environment]::GetEnvironmentVariable("MIDTRANS_MERCHANT_ID")
$Environment = [Environment]::GetEnvironmentVariable("MIDTRANS_ENVIRONMENT")

Write-Host "`n📋 Configuration Summary:" -ForegroundColor Yellow
Write-Host "   Environment: $Environment" -ForegroundColor White
Write-Host "   Merchant ID: $MerchantId" -ForegroundColor White
Write-Host "   Server Key: $($ServerKey.Substring(0, [Math]::Min(20, $ServerKey.Length)))..." -ForegroundColor White
Write-Host "   Client Key: $($ClientKey.Substring(0, [Math]::Min(20, $ClientKey.Length)))..." -ForegroundColor White

# Validate keys format
$IsValid = $true

if ($ServerKey -notmatch '^SB-Mid-server-') {
    Write-Host "❌ Invalid Server Key format" -ForegroundColor Red
    $IsValid = $false
}

if ($ClientKey -notmatch '^SB-Mid-client-') {
    Write-Host "❌ Invalid Client Key format" -ForegroundColor Red
    $IsValid = $false
}

if ($Environment -ne "sandbox" -and $Environment -ne "production") {
    Write-Host "❌ Invalid Environment: $Environment (should be 'sandbox' or 'production')" -ForegroundColor Red
    $IsValid = $false
}

if ($IsValid) {
    Write-Host "✅ Basic validation passed" -ForegroundColor Green
} else {
    Write-Host "❌ Configuration validation failed" -ForegroundColor Red
    exit 1
}

# Test API connectivity
Write-Host "`n🔌 Testing API Connectivity..." -ForegroundColor Yellow

$BaseUrl = if ($Environment -eq "production") {
    "https://api.midtrans.com"
} else {
    "https://api.sandbox.midtrans.com"
}

# Test with a simple ping to Midtrans
try {
    $TestUrl = "$BaseUrl/v2/ping"
    Write-Host "   Testing URL: $TestUrl" -ForegroundColor Gray
    
    # Create base64 encoded auth header
    $Auth = [Convert]::ToBase64String([Text.Encoding]::ASCII.GetBytes("${ServerKey}:"))
    $Headers = @{
        "Authorization" = "Basic $Auth"
        "Content-Type" = "application/json"
    }
    
    $Response = Invoke-RestMethod -Uri $TestUrl -Method GET -Headers $Headers -TimeoutSec 10
    Write-Host "✅ API connectivity test passed" -ForegroundColor Green
    
    if ($Detailed) {
        Write-Host "   Response: $($Response | ConvertTo-Json -Depth 2)" -ForegroundColor Gray
    }
} catch {
    Write-Host "❌ API connectivity test failed: $($_.Exception.Message)" -ForegroundColor Red
    
    if ($Detailed) {
        Write-Host "   Full error: $_" -ForegroundColor Gray
    }
}

# Test payment links
Write-Host "`n💳 Testing Payment Links..." -ForegroundColor Yellow

$PaymentLinks = @(
    @{ Name = "Female Student (Daily)"; Key = "PAYMENT_SISWI_HARIAN_LINK" },
    @{ Name = "Female Student (Monthly)"; Key = "PAYMENT_SISWI_BULANAN_LINK" },
    @{ Name = "Male Student (Daily)"; Key = "PAYMENT_SISWA_HARIAN_LINK" },
    @{ Name = "Male Student (Monthly)"; Key = "PAYMENT_SISWA_BULANAN_LINK" },
    @{ Name = "Non-Student (Monthly)"; Key = "PAYMENT_NON_MAHASISWA_BULANAN_LINK" }
)

foreach ($link in $PaymentLinks) {
    $LinkUrl = [Environment]::GetEnvironmentVariable($link.Key)
    if ($LinkUrl) {
        try {
            $Response = Invoke-WebRequest -Uri $LinkUrl -Method HEAD -TimeoutSec 5
            if ($Response.StatusCode -eq 200) {
                Write-Host "   ✅ $($link.Name): Available" -ForegroundColor Green
            } else {
                Write-Host "   ⚠️  $($link.Name): Unexpected status $($Response.StatusCode)" -ForegroundColor Yellow
            }
        } catch {
            Write-Host "   ❌ $($link.Name): Not accessible" -ForegroundColor Red
            if ($Detailed) {
                Write-Host "      Error: $($_.Exception.Message)" -ForegroundColor Gray
            }
        }
    } else {
        Write-Host "   ❌ $($link.Name): Link not configured" -ForegroundColor Red
    }
}

Write-Host "`n=== Test Complete ===" -ForegroundColor Cyan

if ($IsValid) {
    Write-Host "🎉 Midtrans configuration appears to be working correctly!" -ForegroundColor Green
    Write-Host "`n📝 Next steps:" -ForegroundColor Yellow
    Write-Host "   1. Run: .\deploy-with-env.ps1 -Action up" -ForegroundColor White
    Write-Host "   2. Test your application at http://localhost:8001" -ForegroundColor White
    Write-Host "   3. Check logs: docker-compose logs -f app" -ForegroundColor White
} else {
    Write-Host "⚠️  Please fix the configuration issues above" -ForegroundColor Red
}

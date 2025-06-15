# DevTunnels Configuration Script for Rusunawa
# This script helps configure DevTunnels URLs for local Midtrans webhook testing

param(
    [string]$TunnelUrl = "",
    [switch]$Reset,
    [switch]$Check
)

Write-Host "🌐 DevTunnels Configuration for Rusunawa" -ForegroundColor Blue
Write-Host "=======================================" -ForegroundColor Blue

$envFile = ".env"

if (-not (Test-Path $envFile)) {
    Write-Host "❌ .env file not found!" -ForegroundColor Red
    Write-Host "Run this script from the project root directory." -ForegroundColor Yellow
    exit 1
}

# Function to update environment variable in .env file
function Update-EnvVar {
    param(
        [string]$Key,
        [string]$Value
    )
    
    $envContent = Get-Content $envFile
    $updated = $false
    
    for ($i = 0; $i -lt $envContent.Length; $i++) {
        if ($envContent[$i] -match "^$Key=") {
            $envContent[$i] = "$Key=$Value"
            $updated = $true
            break
        }
    }
    
    if (-not $updated) {
        $envContent += "$Key=$Value"
    }
    
    $envContent | Set-Content $envFile
}

# Function to get current DevTunnel URL from environment
function Get-CurrentTunnelUrl {
    $envContent = Get-Content $envFile
    foreach ($line in $envContent) {
        if ($line -match "^DEV_TUNNEL_URL=(.+)$") {
            return $matches[1]
        }
    }
    return $null
}

# Check current configuration
if ($Check) {
    Write-Host "`n🔍 Current Configuration:" -ForegroundColor Blue
    
    $currentTunnel = Get-CurrentTunnelUrl
    if ($currentTunnel) {
        Write-Host "✅ DevTunnel URL: $currentTunnel" -ForegroundColor Green
        
        # Show what URLs would be used
        Write-Host "`n📋 Effective Midtrans URLs:" -ForegroundColor Blue
        Write-Host "   Notification: $currentTunnel/v1/midtrans/callback" -ForegroundColor Cyan
        Write-Host "   Webhook: $currentTunnel/v1/midtrans/callback" -ForegroundColor Cyan
        Write-Host "   Callback Base: $currentTunnel" -ForegroundColor Cyan
    } else {
        Write-Host "⚠️  No DevTunnel configured - using localhost URLs" -ForegroundColor Yellow
        Write-Host "📋 Current Midtrans URLs:" -ForegroundColor Blue
        Write-Host "   Notification: http://localhost:8001/v1/midtrans/callback" -ForegroundColor Cyan
        Write-Host "   Webhook: http://localhost:8001/v1/midtrans/callback" -ForegroundColor Cyan
        Write-Host "   Callback Base: http://localhost:3000" -ForegroundColor Cyan
    }
    exit 0
}

# Reset to localhost URLs
if ($Reset) {
    Write-Host "🔄 Resetting to localhost URLs..." -ForegroundColor Yellow
    
    # Comment out or remove DEV_TUNNEL_URL
    $envContent = Get-Content $envFile
    for ($i = 0; $i -lt $envContent.Length; $i++) {
        if ($envContent[$i] -match "^DEV_TUNNEL_URL=") {
            $envContent[$i] = "# " + $envContent[$i]
            break
        }
    }
    $envContent | Set-Content $envFile
    
    # Reset Midtrans URLs to localhost
    Update-EnvVar "MIDTRANS_NOTIFICATION_URL" "http://localhost:8001/v1/midtrans/callback"
    Update-EnvVar "MIDTRANS_WEBHOOK_URL" "http://localhost:8001/v1/midtrans/callback"
    Update-EnvVar "MIDTRANS_CALLBACK_BASE_URL" "http://localhost:3000"
    Update-EnvVar "APP_BASE_URL" "http://localhost:8001"
    
    Write-Host "✅ Reset to localhost configuration" -ForegroundColor Green
    exit 0
}

# Set DevTunnel URL
if ($TunnelUrl) {
    # Validate URL format
    if ($TunnelUrl -notmatch "^https://.*\.devtunnels\.ms$") {
        Write-Host "❌ Invalid DevTunnel URL format!" -ForegroundColor Red
        Write-Host "Expected format: https://xxxxx-8001.asse.devtunnels.ms" -ForegroundColor Yellow
        exit 1
    }
    
    Write-Host "🔧 Configuring DevTunnel URL: $TunnelUrl" -ForegroundColor Green
    
    # Update .env file
    Update-EnvVar "DEV_TUNNEL_URL" $TunnelUrl
    Update-EnvVar "MIDTRANS_NOTIFICATION_URL" "$TunnelUrl/v1/midtrans/callback"
    Update-EnvVar "MIDTRANS_WEBHOOK_URL" "$TunnelUrl/v1/midtrans/callback"
    Update-EnvVar "MIDTRANS_CALLBACK_BASE_URL" $TunnelUrl
    Update-EnvVar "APP_BASE_URL" $TunnelUrl
    
    Write-Host "✅ DevTunnel configuration updated!" -ForegroundColor Green
    Write-Host "`n📋 Updated URLs:" -ForegroundColor Blue
    Write-Host "   Notification: $TunnelUrl/v1/midtrans/callback" -ForegroundColor Cyan
    Write-Host "   Webhook: $TunnelUrl/v1/midtrans/callback" -ForegroundColor Cyan
    Write-Host "   Callback Base: $TunnelUrl" -ForegroundColor Cyan
    
    Write-Host "`n⚠️  SECURITY REMINDER:" -ForegroundColor Yellow
    Write-Host "   - This DevTunnel URL is now exposed to the internet" -ForegroundColor Yellow
    Write-Host "   - Don't share this URL publicly" -ForegroundColor Yellow
    Write-Host "   - Use .\scripts\configure-devtunnel.ps1 -Reset when done testing" -ForegroundColor Yellow
    
    exit 0
}

# Show usage if no parameters provided
Write-Host "`n📖 Usage:" -ForegroundColor Blue
Write-Host "   .\scripts\configure-devtunnel.ps1 -TunnelUrl 'https://xxxxx-8001.asse.devtunnels.ms'" -ForegroundColor Cyan
Write-Host "   .\scripts\configure-devtunnel.ps1 -Check" -ForegroundColor Cyan
Write-Host "   .\scripts\configure-devtunnel.ps1 -Reset" -ForegroundColor Cyan

Write-Host "`n💡 Examples:" -ForegroundColor Blue
Write-Host "   # Set DevTunnel for webhook testing" -ForegroundColor Gray
Write-Host "   .\scripts\configure-devtunnel.ps1 -TunnelUrl 'https://qtd9x9cp-8001.asse.devtunnels.ms'" -ForegroundColor Cyan
Write-Host "" -ForegroundColor Gray
Write-Host "   # Check current configuration" -ForegroundColor Gray
Write-Host "   .\scripts\configure-devtunnel.ps1 -Check" -ForegroundColor Cyan
Write-Host "" -ForegroundColor Gray
Write-Host "   # Reset to localhost" -ForegroundColor Gray
Write-Host "   .\scripts\configure-devtunnel.ps1 -Reset" -ForegroundColor Cyan

Write-Host "`n🔗 How to get your DevTunnel URL:" -ForegroundColor Blue
Write-Host "   1. In Visual Studio, go to Debug > Options > DevTunnels" -ForegroundColor White
Write-Host "   2. Or use: devtunnel show" -ForegroundColor White
Write-Host "   3. Copy the HTTPS URL that maps to port 8001" -ForegroundColor White

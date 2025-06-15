# Dynamic Environment Configuration Script
# This script helps configure URLs based on deployment environment

param(
    [Parameter(Mandatory=$false)]
    [ValidateSet("local", "tunnel", "production")]
    [string]$Environment = "local",
    
    [Parameter(Mandatory=$false)]
    [string]$TunnelUrl = "",
    
    [Parameter(Mandatory=$false)]
    [string]$ProductionDomain = ""
)

Write-Host "🌐 Rusunawa Environment Configuration" -ForegroundColor Green
Write-Host "====================================" -ForegroundColor Green

$envFile = ".env"

if (-not (Test-Path $envFile)) {
    Write-Host "❌ .env file not found!" -ForegroundColor Red
    exit 1
}

# Read current .env content
$envContent = Get-Content $envFile

function Update-EnvVar {
    param(
        [string]$VarName,
        [string]$NewValue,
        [ref]$Content
    )
    
    $found = $false
    for ($i = 0; $i -lt $Content.Value.Length; $i++) {
        if ($Content.Value[$i] -match "^$VarName=") {
            $Content.Value[$i] = "$VarName=$NewValue"
            $found = $true
            break
        }
    }
    
    if (-not $found) {
        $Content.Value += "$VarName=$NewValue"
    }
}

switch ($Environment) {
    "local" {
        Write-Host "🏠 Configuring for LOCAL development..." -ForegroundColor Blue
        
        Update-EnvVar "APP_BASE_URL" "http://localhost:8001" ([ref]$envContent)
        Update-EnvVar "MIDTRANS_CALLBACK_BASE_URL" "http://localhost:3000" ([ref]$envContent)
        Update-EnvVar "MIDTRANS_NOTIFICATION_URL" "http://localhost:8001/v1/midtrans/callback" ([ref]$envContent)
        Update-EnvVar "MIDTRANS_WEBHOOK_URL" "http://localhost:8001/v1/midtrans/callback" ([ref]$envContent)
        
        Write-Host "✅ Configured for local development" -ForegroundColor Green
    }
    
    "tunnel" {
        if (-not $TunnelUrl) {
            Write-Host "❌ TunnelUrl parameter required for tunnel environment!" -ForegroundColor Red
            Write-Host "Usage: .\scripts\configure-env.ps1 -Environment tunnel -TunnelUrl 'https://your-tunnel-url.com'" -ForegroundColor Yellow
            exit 1
        }
        
        Write-Host "🚇 Configuring for TUNNEL deployment..." -ForegroundColor Blue
        Write-Host "Tunnel URL: $TunnelUrl" -ForegroundColor Cyan
        
        Update-EnvVar "APP_BASE_URL" $TunnelUrl ([ref]$envContent)
        Update-EnvVar "MIDTRANS_CALLBACK_BASE_URL" $TunnelUrl ([ref]$envContent)
        Update-EnvVar "MIDTRANS_NOTIFICATION_URL" "$TunnelUrl/v1/midtrans/callback" ([ref]$envContent)
        Update-EnvVar "MIDTRANS_WEBHOOK_URL" "$TunnelUrl/v1/midtrans/callback" ([ref]$envContent)
        
        Write-Host "✅ Configured for tunnel deployment" -ForegroundColor Green
    }
    
    "production" {
        if (-not $ProductionDomain) {
            Write-Host "❌ ProductionDomain parameter required for production environment!" -ForegroundColor Red
            Write-Host "Usage: .\scripts\configure-env.ps1 -Environment production -ProductionDomain 'https://your-domain.com'" -ForegroundColor Yellow
            exit 1
        }
        
        Write-Host "🚀 Configuring for PRODUCTION deployment..." -ForegroundColor Blue
        Write-Host "Production Domain: $ProductionDomain" -ForegroundColor Cyan
        
        Update-EnvVar "APP_BASE_URL" $ProductionDomain ([ref]$envContent)
        Update-EnvVar "MIDTRANS_CALLBACK_BASE_URL" $ProductionDomain ([ref]$envContent)
        Update-EnvVar "MIDTRANS_NOTIFICATION_URL" "$ProductionDomain/v1/midtrans/callback" ([ref]$envContent)
        Update-EnvVar "MIDTRANS_WEBHOOK_URL" "$ProductionDomain/v1/midtrans/callback" ([ref]$envContent)
        
        # Switch to production Midtrans environment
        Update-EnvVar "MIDTRANS_ENVIRONMENT" "production" ([ref]$envContent)
        Update-EnvVar "MIDTRANS_DEBUG" "false" ([ref]$envContent)
        
        Write-Host "✅ Configured for production deployment" -ForegroundColor Green
        Write-Host "⚠️  Remember to use production Midtrans keys!" -ForegroundColor Yellow
    }
}

# Write updated content back to .env
$envContent | Set-Content $envFile

Write-Host "`n📋 Current Configuration:" -ForegroundColor Blue
Write-Host "=========================" -ForegroundColor Blue

# Display relevant environment variables
$relevantVars = @(
    "APP_BASE_URL",
    "MIDTRANS_CALLBACK_BASE_URL", 
    "MIDTRANS_NOTIFICATION_URL",
    "MIDTRANS_WEBHOOK_URL",
    "MIDTRANS_ENVIRONMENT",
    "MIDTRANS_DEBUG"
)

foreach ($var in $relevantVars) {
    $line = $envContent | Where-Object { $_ -match "^$var=" }
    if ($line) {
        Write-Host $line -ForegroundColor Cyan
    }
}

Write-Host "`n💡 Usage Examples:" -ForegroundColor Blue
Write-Host "# Configure for local development" -ForegroundColor Gray
Write-Host ".\scripts\configure-env.ps1 -Environment local" -ForegroundColor White
Write-Host ""
Write-Host "# Configure for ngrok/devtunnel" -ForegroundColor Gray
Write-Host ".\scripts\configure-env.ps1 -Environment tunnel -TunnelUrl 'https://abc123.ngrok.io'" -ForegroundColor White
Write-Host ""
Write-Host "# Configure for production" -ForegroundColor Gray
Write-Host ".\scripts\configure-env.ps1 -Environment production -ProductionDomain 'https://rusunawa.com'" -ForegroundColor White

Write-Host "`n🔄 Restart your application for changes to take effect." -ForegroundColor Yellow

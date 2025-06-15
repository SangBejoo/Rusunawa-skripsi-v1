# Environment Variables Validation Script
# This script validates that Docker Compose can read environment variables

Write-Host "🔍 Environment Variables Validation" -ForegroundColor Green
Write-Host "===================================" -ForegroundColor Green

# Check if .env file exists
if (-not (Test-Path ".env")) {
    Write-Host "❌ .env file not found in current directory!" -ForegroundColor Red
    Write-Host "Current directory: $(Get-Location)" -ForegroundColor Yellow
    exit 1
}

Write-Host "✅ .env file found" -ForegroundColor Green

# Check if docker-compose.yaml exists
if (-not (Test-Path "deployment\docker-compose.yaml")) {
    Write-Host "❌ docker-compose.yaml not found!" -ForegroundColor Red
    exit 1
}

Write-Host "✅ docker-compose.yaml found" -ForegroundColor Green

# Read and validate environment variables
Write-Host "`n📋 Checking environment variables..." -ForegroundColor Blue

$requiredVars = @(
    "MIDTRANS_SERVER_KEY",
    "MIDTRANS_CLIENT_KEY", 
    "MIDTRANS_MERCHANT_ID",
    "MIDTRANS_WEBHOOK_URL",
    "MIDTRANS_NOTIFICATION_URL",
    "MIDTRANS_CALLBACK_BASE_URL",
    "GEMINI_API_KEY",
    "SMTP_USERNAME",
    "SMTP_PASSWORD",
    "EMAIL_SENDER_ADDRESS",
    "APP_BASE_URL"
)

$envContent = Get-Content ".env"
$foundVars = @{}
$missingVars = @()

# Parse .env file
foreach ($line in $envContent) {
    if ($line -match "^([^#][^=]+)=(.*)$") {
        $key = $matches[1].Trim()
        $value = $matches[2].Trim()
        $foundVars[$key] = $value
    }
}

# Check required variables
foreach ($var in $requiredVars) {
    if ($foundVars.ContainsKey($var) -and $foundVars[$var] -ne "") {
        Write-Host "✅ $var = $($foundVars[$var].Substring(0, [Math]::Min(20, $foundVars[$var].Length)))..." -ForegroundColor Green
    } else {
        Write-Host "❌ $var is missing or empty" -ForegroundColor Red
        $missingVars += $var
    }
}

if ($missingVars.Count -gt 0) {
    Write-Host "`n🚨 Missing environment variables:" -ForegroundColor Red
    foreach ($var in $missingVars) {
        Write-Host "   - $var" -ForegroundColor Yellow
    }
    exit 1
}

Write-Host "`n🧪 Testing Docker Compose configuration..." -ForegroundColor Blue

# Test docker-compose config
try {
    $configTest = docker-compose -f deployment/docker-compose.yaml config --quiet 2>&1
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✅ Docker Compose configuration is valid" -ForegroundColor Green
    } else {
        Write-Host "❌ Docker Compose configuration error:" -ForegroundColor Red
        Write-Host $configTest -ForegroundColor Yellow
        exit 1
    }
} catch {
    Write-Host "⚠️  Could not test Docker Compose (docker-compose not found or not running)" -ForegroundColor Yellow
}

Write-Host "`n🎉 All environment variables are properly configured!" -ForegroundColor Green
Write-Host "`n💡 To start the application:" -ForegroundColor Blue
Write-Host "   cd deployment" -ForegroundColor Cyan
Write-Host "   docker-compose up --build" -ForegroundColor Cyan

Write-Host "`n🔧 If you still get environment variable warnings:" -ForegroundColor Blue
Write-Host "   1. Stop all containers: docker-compose down" -ForegroundColor Cyan
Write-Host "   2. Rebuild with no cache: docker-compose build --no-cache" -ForegroundColor Cyan
Write-Host "   3. Start fresh: docker-compose up --build" -ForegroundColor Cyan

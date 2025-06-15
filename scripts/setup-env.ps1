# Environment Variables Setup Script for Rusunawa
# This script helps set up environment variables securely

Write-Host "🔐 Rusunawa Environment Variables Setup" -ForegroundColor Green
Write-Host "=====================================" -ForegroundColor Green

# Check if .env file exists
if (-not (Test-Path ".env")) {
    Write-Host "❌ .env file not found!" -ForegroundColor Red
    Write-Host "📋 Creating .env file from template..." -ForegroundColor Yellow
    
    if (Test-Path ".env.example") {
        Copy-Item ".env.example" ".env"
        Write-Host "✅ .env file created from .env.example" -ForegroundColor Green
        Write-Host "📝 Please edit the .env file and add your actual API keys" -ForegroundColor Yellow
    } else {
        Write-Host "❌ .env.example not found!" -ForegroundColor Red
        exit 1
    }
} else {
    Write-Host "✅ .env file found" -ForegroundColor Green
}

# Function to check if environment variable is set and not a placeholder
function Test-EnvVar {
    param(
        [string]$VarName,
        [string]$PlaceholderPattern = "YOUR_.*_HERE|xxxxxxxxxxxxxxxx"
    )
    
    $value = Get-Content ".env" | Where-Object { $_ -match "^$VarName=" } | ForEach-Object { $_.Split('=', 2)[1] }
    
    if (-not $value -or $value -match $PlaceholderPattern) {
        return $false
    }
    return $true
}

# Check critical environment variables
Write-Host "`n🔍 Checking critical environment variables..." -ForegroundColor Blue

$criticalVars = @(
    "MIDTRANS_SERVER_KEY",
    "MIDTRANS_CLIENT_KEY", 
    "GEMINI_API_KEY"
)

$allSet = $true

foreach ($var in $criticalVars) {
    if (Test-EnvVar $var) {
        Write-Host "✅ $var is set" -ForegroundColor Green
    } else {
        Write-Host "❌ $var is not set or still using placeholder" -ForegroundColor Red
        $allSet = $false
    }
}

if (-not $allSet) {
    Write-Host "`n⚠️  WARNING: Some critical environment variables are not properly configured!" -ForegroundColor Yellow
    Write-Host "📝 Please edit your .env file and replace placeholder values with actual API keys" -ForegroundColor Yellow
    Write-Host "📚 Refer to .env.example for the correct format" -ForegroundColor Yellow
} else {
    Write-Host "`n🎉 All critical environment variables are configured!" -ForegroundColor Green
}

# Security check
Write-Host "`n🔒 Security Check..." -ForegroundColor Blue

# Check if .env is in .gitignore
if (Test-Path ".gitignore") {
    $gitignoreContent = Get-Content ".gitignore"
    if ($gitignoreContent -contains ".env" -or $gitignoreContent -contains "*.env") {
        Write-Host "✅ .env is properly excluded from Git" -ForegroundColor Green
    } else {
        Write-Host "⚠️  WARNING: .env might not be excluded from Git!" -ForegroundColor Yellow
        Write-Host "📝 Make sure .env is listed in your .gitignore file" -ForegroundColor Yellow
    }
} else {
    Write-Host "❌ .gitignore not found!" -ForegroundColor Red
}

Write-Host "`n📋 Next steps:" -ForegroundColor Blue
Write-Host "1. Edit .env file with your actual API keys" -ForegroundColor White
Write-Host "2. Never commit .env file to Git" -ForegroundColor White
Write-Host "3. Use .env.example as template for team members" -ForegroundColor White
Write-Host "4. For production, use .env.production.example as reference" -ForegroundColor White

Write-Host "`n🔗 Useful links:" -ForegroundColor Blue
Write-Host "• Midtrans Dashboard: https://dashboard.midtrans.com/" -ForegroundColor Cyan
Write-Host "• Google AI Studio: https://aistudio.google.com/app/apikey" -ForegroundColor Cyan

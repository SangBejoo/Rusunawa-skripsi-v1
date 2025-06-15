# Security Validation Script for Rusunawa Project
# This script validates that all API keys are properly secured

param(
    [switch]$Fix,
    [switch]$CheckOnly
)

Write-Host "🔐 Rusunawa Security Validation" -ForegroundColor Green
Write-Host "==============================" -ForegroundColor Green

$projectRoot = Get-Location
$envFile = Join-Path $projectRoot ".env"
$dockerComposeFile = Join-Path $projectRoot "deployment\docker-compose.yaml"
$gitIgnoreFile = Join-Path $projectRoot ".gitignore"

$issues = @()
$criticalIssues = @()

# Function to check if a value looks like a real API key
function Test-RealAPIKey {
    param([string]$value)
    
    # Check for patterns that indicate real keys
    $realKeyPatterns = @(
        "AIzaSy[A-Za-z0-9_-]{33}",  # Google API key pattern
        "SB-Mid-server-[A-Za-z0-9]+", # Midtrans sandbox server key
        "SB-Mid-client-[A-Za-z0-9]+", # Midtrans sandbox client key
        "Mid-server-[A-Za-z0-9]+",    # Midtrans production server key
        "Mid-client-[A-Za-z0-9]+",    # Midtrans production client key
        "[a-z]{4} [a-z]{4} [a-z]{4} [a-z]{4}" # Gmail app password pattern
    )
    
    foreach ($pattern in $realKeyPatterns) {
        if ($value -match $pattern) {
            return $true
        }
    }
    return $false
}

Write-Host "`n1. 🔍 Checking .env file..." -ForegroundColor Blue

if (Test-Path $envFile) {
    Write-Host "✅ .env file exists" -ForegroundColor Green
    
    $envContent = Get-Content $envFile
    $suspiciousKeys = @()
    
    foreach ($line in $envContent) {
        if ($line -match "^([^=]+)=(.+)$") {
            $key = $matches[1]
            $value = $matches[2]
            
            if (Test-RealAPIKey $value) {
                $suspiciousKeys += "$key=$value"
            }
        }
    }
    
    if ($suspiciousKeys.Count -gt 0) {
        Write-Host "🚨 CRITICAL: Real API keys detected in .env file!" -ForegroundColor Red
        foreach ($key in $suspiciousKeys) {
            Write-Host "   - $key" -ForegroundColor Yellow
        }
        $criticalIssues += "Real API keys found in .env file"
    } else {
        Write-Host "✅ No suspicious API keys detected" -ForegroundColor Green
    }
} else {
    Write-Host "❌ .env file not found" -ForegroundColor Red
    $issues += ".env file missing"
}

Write-Host "`n2. 🔍 Checking docker-compose.yaml..." -ForegroundColor Blue

if (Test-Path $dockerComposeFile) {
    Write-Host "✅ docker-compose.yaml exists" -ForegroundColor Green
    
    $dockerContent = Get-Content $dockerComposeFile -Raw
    
    # Check for hardcoded API keys
    if (Test-RealAPIKey $dockerContent) {
        Write-Host "🚨 CRITICAL: Hardcoded API keys found in docker-compose.yaml!" -ForegroundColor Red
        $criticalIssues += "Hardcoded API keys in docker-compose.yaml"
    } else {
        Write-Host "✅ No hardcoded API keys detected" -ForegroundColor Green
    }
    
    # Check for environment variable usage
    $envVarPattern = '\$\{[^}]+\}'
    $envVarMatches = [regex]::Matches($dockerContent, $envVarPattern)
    
    if ($envVarMatches.Count -gt 0) {
        Write-Host "✅ Using environment variables: $($envVarMatches.Count) variables found" -ForegroundColor Green
    } else {
        Write-Host "⚠️  No environment variables detected" -ForegroundColor Yellow
        $issues += "No environment variables in docker-compose"
    }
} else {
    Write-Host "❌ docker-compose.yaml not found" -ForegroundColor Red
    $issues += "docker-compose.yaml missing"
}

Write-Host "`n3. 🔍 Checking .gitignore..." -ForegroundColor Blue

if (Test-Path $gitIgnoreFile) {
    $gitIgnoreContent = Get-Content $gitIgnoreFile
    
    if ($gitIgnoreContent -contains ".env" -or $gitIgnoreContent -match "\.env") {
        Write-Host "✅ .env is properly excluded from Git" -ForegroundColor Green
    } else {
        Write-Host "🚨 CRITICAL: .env is NOT excluded from Git!" -ForegroundColor Red
        $criticalIssues += ".env not in .gitignore"
    }
} else {
    Write-Host "❌ .gitignore not found" -ForegroundColor Red
    $issues += ".gitignore missing"
}

Write-Host "`n4. 🔍 Checking source code..." -ForegroundColor Blue

$sourceFiles = Get-ChildItem -Path "." -Include "*.go" -Recurse
$hardcodedKeys = @()

foreach ($file in $sourceFiles) {
    $content = Get-Content $file.FullName -Raw
    if (Test-RealAPIKey $content) {
        $hardcodedKeys += $file.FullName
    }
}

if ($hardcodedKeys.Count -gt 0) {
    Write-Host "🚨 CRITICAL: Hardcoded API keys found in source code!" -ForegroundColor Red
    foreach ($file in $hardcodedKeys) {
        Write-Host "   - $file" -ForegroundColor Yellow
    }
    $criticalIssues += "Hardcoded API keys in source code"
} else {
    Write-Host "✅ No hardcoded API keys in source code" -ForegroundColor Green
}

# Summary
Write-Host "`n📊 SECURITY SUMMARY" -ForegroundColor Blue
Write-Host "===================" -ForegroundColor Blue

if ($criticalIssues.Count -eq 0 -and $issues.Count -eq 0) {
    Write-Host "🎉 ALL SECURITY CHECKS PASSED!" -ForegroundColor Green
    Write-Host "Your API keys are properly secured." -ForegroundColor Green
} else {
    if ($criticalIssues.Count -gt 0) {
        Write-Host "🚨 CRITICAL SECURITY ISSUES:" -ForegroundColor Red
        foreach ($issue in $criticalIssues) {
            Write-Host "   - $issue" -ForegroundColor Red
        }
    }
    
    if ($issues.Count -gt 0) {
        Write-Host "⚠️  WARNINGS:" -ForegroundColor Yellow
        foreach ($issue in $issues) {
            Write-Host "   - $issue" -ForegroundColor Yellow
        }
    }
}

Write-Host "`n💡 RECOMMENDED ACTIONS:" -ForegroundColor Blue

if ($criticalIssues -contains "Real API keys found in .env file") {
    Write-Host "1. 🔄 Regenerate ALL exposed API keys immediately:" -ForegroundColor Yellow
    Write-Host "   • Midtrans: https://dashboard.midtrans.com/" -ForegroundColor Cyan
    Write-Host "   • Google Gemini: https://aistudio.google.com/app/apikey" -ForegroundColor Cyan
    Write-Host "   • Gmail: https://myaccount.google.com/apppasswords" -ForegroundColor Cyan
    Write-Host "2. ✏️  Update .env file with new keys" -ForegroundColor Yellow
}

Write-Host "3. 🔐 Never share real API keys in conversations or documentation" -ForegroundColor Yellow
Write-Host "4. 📋 Use .env.example for team members" -ForegroundColor Yellow
Write-Host "5. 🚀 Consider using cloud secret managers for production" -ForegroundColor Yellow

if ($criticalIssues.Count -gt 0) {
    exit 1
} else {
    exit 0
}

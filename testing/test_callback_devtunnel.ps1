#!/usr/bin/env pwsh

# Midtrans Callback Testing Script for DevTunnels
# This script tests the Midtrans callback endpoint with your DevTunnel URL

param(
    [string]$TunnelUrl = "https://qtd9x9cp-8001.asse.devtunnels.ms",
    [switch]$Verbose = $false
)

Write-Host "=== Midtrans DevTunnel Callback Testing ===" -ForegroundColor Green
Write-Host "Testing callback endpoint: $TunnelUrl/v1/midtrans/callback" -ForegroundColor Yellow

# Test 1: Check if DevTunnel is accessible
Write-Host "`n1. Testing DevTunnel accessibility..." -ForegroundColor Cyan
try {
    $response = Invoke-WebRequest -Uri "$TunnelUrl/health" -Method GET -TimeoutSec 10 -ErrorAction Stop
    Write-Host "✅ DevTunnel is accessible (Status: $($response.StatusCode))" -ForegroundColor Green
} catch {
    Write-Host "❌ DevTunnel is not accessible: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "   Please check if your DevTunnel is running and accessible." -ForegroundColor Yellow
    exit 1
}

# Test 2: Test callback endpoint
Write-Host "`n2. Testing callback endpoint..." -ForegroundColor Cyan
try {
    $testCallbackData = @{
        "transaction_time" = "2025-06-12 10:30:00"
        "transaction_status" = "settlement"
        "transaction_id" = "test-devtunnel-$(Get-Date -Format 'yyyyMMddHHmmss')"
        "status_message" = "midtrans payment notification"
        "status_code" = "200"
        "signature_key" = "test_signature_devtunnel"
        "payment_type" = "bank_transfer"
        "order_id" = "ORDER-1-devtunnel-test"
        "merchant_id" = "G793700637"
        "gross_amount" = "100000.00"
        "fraud_status" = "accept"
        "currency" = "IDR"
    } | ConvertTo-Json

    $headers = @{
        "Content-Type" = "application/json"
        "User-Agent" = "Midtrans-DevTunnel-Test"
    }

    $response = Invoke-WebRequest -Uri "$TunnelUrl/v1/midtrans/callback" -Method POST -Body $testCallbackData -Headers $headers -TimeoutSec 30 -ErrorAction Stop
    
    Write-Host "✅ Callback endpoint is accessible (Status: $($response.StatusCode))" -ForegroundColor Green
    
    if ($Verbose) {
        Write-Host "Response Body:" -ForegroundColor Yellow
        Write-Host $response.Content -ForegroundColor Gray
    }
    
    # Parse response to check if it's successful
    try {
        $responseData = $response.Content | ConvertFrom-Json
        if ($responseData.status -eq "success") {
            Write-Host "✅ Callback processed successfully" -ForegroundColor Green
        } else {
            Write-Host "⚠️  Callback processed but with status: $($responseData.status)" -ForegroundColor Yellow
            if ($responseData.message) {
                Write-Host "   Message: $($responseData.message)" -ForegroundColor Gray
            }
        }
    } catch {
        Write-Host "⚠️  Response received but could not parse JSON" -ForegroundColor Yellow
    }
    
} catch {
    Write-Host "❌ Callback endpoint error: $($_.Exception.Message)" -ForegroundColor Red
    if ($_.Exception.Response) {
        Write-Host "   HTTP Status: $($_.Exception.Response.StatusCode)" -ForegroundColor Gray
        Write-Host "   HTTP Status Description: $($_.Exception.Response.StatusDescription)" -ForegroundColor Gray
    }
}

# Test 3: Database verification
Write-Host "`n3. Checking database for callback entries..." -ForegroundColor Cyan
try {
    Write-Host "Checking midtrans_transactions table..." -ForegroundColor Yellow
    
    # Change to deployment directory and run database query
    Push-Location "deployment"
    
    $dbResult = docker-compose exec -T db psql -U postgres -d postgres -c "SELECT transaction_id, order_id, transaction_status, gross_amount, created_at FROM midtrans_transactions ORDER BY created_at DESC LIMIT 3;" 2>$null
    
    if ($dbResult) {
        Write-Host "✅ Recent Midtrans transactions:" -ForegroundColor Green
        Write-Host $dbResult -ForegroundColor Gray
    } else {
        Write-Host "⚠️  No recent transactions found or database not accessible" -ForegroundColor Yellow
    }
    
    Write-Host "`nChecking payments table..." -ForegroundColor Yellow
    $paymentResult = docker-compose exec -T db psql -U postgres -d postgres -c "SELECT payment_id, amount, status, payment_method, transaction_id, created_at FROM payments WHERE transaction_id IS NOT NULL ORDER BY created_at DESC LIMIT 3;" 2>$null
    
    if ($paymentResult) {
        Write-Host "✅ Recent payments with transaction IDs:" -ForegroundColor Green
        Write-Host $paymentResult -ForegroundColor Gray
    } else {
        Write-Host "⚠️  No recent payments with transaction IDs found" -ForegroundColor Yellow
    }
    
    Pop-Location
    
} catch {
    Write-Host "❌ Database check failed: $($_.Exception.Message)" -ForegroundColor Red
    Pop-Location
}

# Test 4: Webhook URL configuration check
Write-Host "`n4. Verifying webhook configuration..." -ForegroundColor Cyan
Write-Host "Expected Notification URL: $TunnelUrl/v1/midtrans/callback" -ForegroundColor Yellow
Write-Host ""
Write-Host "To complete the setup:" -ForegroundColor Green
Write-Host "1. 🌐 Login to Midtrans Dashboard: https://dashboard.sandbox.midtrans.com/" -ForegroundColor White
Write-Host "2. 🔧 Go to Settings > Configuration > Payment Notification URL" -ForegroundColor White
Write-Host "3. 📝 Set Notification URL to: $TunnelUrl/v1/midtrans/callback" -ForegroundColor Yellow
Write-Host "4. 💾 Save the configuration" -ForegroundColor White
Write-Host ""

# Test 5: Application logs
Write-Host "5. Checking application logs for recent callback activity..." -ForegroundColor Cyan
try {
    Push-Location "deployment"
    
    $logOutput = docker-compose logs --tail=20 app 2>$null | Where-Object { $_ -match "callback|midtrans|webhook" }
    
    if ($logOutput) {
        Write-Host "✅ Recent callback-related logs:" -ForegroundColor Green
        $logOutput | ForEach-Object { Write-Host $_ -ForegroundColor Gray }
    } else {
        Write-Host "⚠️  No recent callback activity in logs" -ForegroundColor Yellow
    }
    
    Pop-Location
    
} catch {
    Write-Host "❌ Could not retrieve application logs: $($_.Exception.Message)" -ForegroundColor Red
    Pop-Location
}

Write-Host "`n=== Summary ===" -ForegroundColor Green
Write-Host "DevTunnel URL: $TunnelUrl" -ForegroundColor White
Write-Host "Callback Endpoint: $TunnelUrl/v1/midtrans/callback" -ForegroundColor White
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Yellow
Write-Host "1. Make sure to update Midtrans Dashboard with the new webhook URL" -ForegroundColor White
Write-Host "2. Restart the application to apply configuration changes:" -ForegroundColor White
Write-Host "   cd deployment && docker-compose restart app" -ForegroundColor Gray
Write-Host "3. Test with real Midtrans payment to verify callbacks work" -ForegroundColor White
Write-Host ""
Write-Host "To monitor callback activity:" -ForegroundColor Yellow
Write-Host "docker-compose logs -f app | findstr /i callback" -ForegroundColor Gray

Write-Host "`nTesting completed!" -ForegroundColor Green

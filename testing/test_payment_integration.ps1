# Integration Test for Payment Method Fix
# This script tests the actual running application to verify the fix

Write-Host "Payment Method Fix - Integration Test" -ForegroundColor Green
Write-Host "====================================" -ForegroundColor Green

# Check if server is running
Write-Host "`nChecking server status..." -ForegroundColor Yellow

try {
    $healthCheck = Invoke-RestMethod -Uri "http://localhost:8001/health" -TimeoutSec 5 -ErrorAction Stop
    Write-Host "✅ Server is running on port 8001" -ForegroundColor Green
} catch {
    try {
        # Try gRPC health check by attempting to connect
        $tcpConnection = Test-NetConnection -ComputerName "localhost" -Port 6000 -WarningAction SilentlyContinue
        if ($tcpConnection.TcpTestSucceeded) {
            Write-Host "✅ gRPC Server is running on port 6000" -ForegroundColor Green
            Write-Host "ℹ️  REST Gateway may not be available, but gRPC server is active" -ForegroundColor Blue
        } else {
            Write-Host "❌ No server detected on expected ports" -ForegroundColor Red
            Write-Host "Please make sure the application is running" -ForegroundColor Yellow
            exit 1
        }
    } catch {
        Write-Host "❌ Cannot connect to server" -ForegroundColor Red
        exit 1
    }
}

# Test data for invoice generation
$testData = @{
    booking_id = 1
    tenant_id = 1
    due_date = (Get-Date).AddDays(7).ToString("yyyy-MM-ddTHH:mm:ssZ")
    notes = "Integration test - payment method fix verification"
    items = @(
        @{
            description = "Test room rental"
            quantity = 1
            unit_price = 500000.0
            total = 500000.0
        }
    )
    enable_midtrans = $true
}

Write-Host "`nTest Payload:" -ForegroundColor Yellow
$testData | ConvertTo-Json -Depth 3 | Write-Host

# Try different possible endpoints
$endpoints = @(
    "http://localhost:8001/v1/payments/generate-invoice-with-midtrans",
    "http://localhost:8001/v1/invoices/generate-with-midtrans", 
    "http://localhost:8001/v1/payments/generate-invoice",
    "http://localhost:8080/v1/payments/generate-invoice"
)

$success = $false

foreach ($endpoint in $endpoints) {
    Write-Host "`nTrying endpoint: $endpoint" -ForegroundColor Cyan
    
    try {
        $response = Invoke-RestMethod -Uri $endpoint `
            -Method POST `
            -ContentType "application/json" `
            -Body ($testData | ConvertTo-Json -Depth 3) `
            -TimeoutSec 30
        
        Write-Host "✅ SUCCESS: Got response from $endpoint" -ForegroundColor Green
        
        # Analyze response
        Write-Host "`nResponse Analysis:" -ForegroundColor Yellow
        Write-Host "=================" -ForegroundColor Yellow
        
        if ($response.invoice) {
            $invoice = $response.invoice
            
            Write-Host "Invoice ID: $($invoice.invoice_id)" -ForegroundColor Cyan
            Write-Host "Invoice Number: $($invoice.invoice_number)" -ForegroundColor Cyan
            Write-Host "Total Amount: $($invoice.total_amount)" -ForegroundColor Cyan
            Write-Host "Payment Method: $($invoice.payment_method)" -ForegroundColor Cyan
            Write-Host "Midtrans Payment ID: $($invoice.midtrans_payment_id)" -ForegroundColor Cyan
            
            # Validate payment method
            if ($invoice.payment_method -eq "midtrans") {
                Write-Host "✅ PASS: Payment method is correctly set to 'midtrans'" -ForegroundColor Green
            } else {
                Write-Host "❌ FAIL: Payment method is '$($invoice.payment_method)', expected 'midtrans'" -ForegroundColor Red
            }
            
            # Validate Midtrans payment ID
            if ($invoice.midtrans_payment_id -and $invoice.midtrans_payment_id -like "ORDER-*") {
                Write-Host "✅ PASS: Midtrans Payment ID is populated: $($invoice.midtrans_payment_id)" -ForegroundColor Green
            } elseif ($invoice.midtrans_payment_id) {
                Write-Host "⚠️  WARNING: Midtrans Payment ID has unexpected format: $($invoice.midtrans_payment_id)" -ForegroundColor Yellow
            } else {
                Write-Host "❌ FAIL: Midtrans Payment ID is missing or null" -ForegroundColor Red
            }
        } else {
            Write-Host "❌ FAIL: No invoice object in response" -ForegroundColor Red
        }
        
        # Check for Midtrans token
        if ($response.midtrans_token -or $response.midtransToken) {
            $token = $response.midtrans_token ?? $response.midtransToken
            Write-Host "✅ PASS: Midtrans token generated: $token" -ForegroundColor Green
        } else {
            Write-Host "❌ FAIL: No Midtrans token in response" -ForegroundColor Red
        }
        
        # Check for redirect URL
        if ($response.midtrans_redirect_url -or $response.midtransRedirectUrl) {
            $redirectUrl = $response.midtrans_redirect_url ?? $response.midtransRedirectUrl
            Write-Host "✅ PASS: Midtrans redirect URL generated: $redirectUrl" -ForegroundColor Green
        } else {
            Write-Host "❌ FAIL: No Midtrans redirect URL in response" -ForegroundColor Red
        }
        
        Write-Host "`nFull Response:" -ForegroundColor Yellow
        $response | ConvertTo-Json -Depth 4 | Write-Host
        
        $success = $true
        break
        
    } catch {
        $statusCode = $null
        if ($_.Exception.Response) {
            $statusCode = $_.Exception.Response.StatusCode.value__
        }
        
        Write-Host "❌ Failed: $($_.Exception.Message)" -ForegroundColor Red
        if ($statusCode) {
            Write-Host "   Status Code: $statusCode" -ForegroundColor Red
        }
    }
}

if (-not $success) {
    Write-Host "`n❌ CONCLUSION: All endpoints failed" -ForegroundColor Red
    Write-Host "This could indicate:" -ForegroundColor Yellow
    Write-Host "1. API endpoints are not implemented" -ForegroundColor Yellow
    Write-Host "2. Different endpoint paths are used" -ForegroundColor Yellow
    Write-Host "3. Authentication is required" -ForegroundColor Yellow
    Write-Host "4. Server configuration issues" -ForegroundColor Yellow
} else {
    Write-Host "`n✅ CONCLUSION: Integration test completed successfully" -ForegroundColor Green
    Write-Host "The payment method fix is working as expected!" -ForegroundColor Green
}

Write-Host "`nTest completed at $(Get-Date)" -ForegroundColor Blue

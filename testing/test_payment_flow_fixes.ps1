# Test Payment Flow Fixes - Manual Payment with Correct Invoice Method
# This script validates that the payment system correctly sets invoice payment_method

Write-Host "🔧 Testing Payment Flow Fixes - Invoice Payment Method Issue" -ForegroundColor Cyan
Write-Host "================================================================" -ForegroundColor Cyan

# Test data
$tenantId = 1
$bookingId = 123
$dueDate = (Get-Date).AddDays(7).ToString("yyyy-MM-ddTHH:mm:ssZ")

# Headers for API requests
$headers = @{
    "Content-Type" = "application/json"
    "Accept" = "application/json"
}

Write-Host "`n🎯 Test 1: Manual Payment Flow (enable_midtrans = false)" -ForegroundColor Yellow
Write-Host "------------------------------------------------------" -ForegroundColor Yellow

$manualInvoiceRequest = @{
    booking_id = $bookingId
    tenant_id = $tenantId
    due_date = $dueDate
    notes = "Test manual payment invoice generation"
    items = @(
        @{
            description = "Room rental payment"
            quantity = 1
            unit_price = 500000
            total = 500000
        }
    )
    enable_midtrans = $false
} | ConvertTo-Json -Depth 3

try {
    Write-Host "📤 Sending request to /v1/invoices/generate with enable_midtrans=false..." -ForegroundColor White
    $manualResponse = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" `
        -Method POST `
        -Headers $headers `
        -Body $manualInvoiceRequest `
        -TimeoutSec 30
    
    Write-Host "✅ Manual Invoice Response:" -ForegroundColor Green
    $manualResponse | ConvertTo-Json -Depth 5 | Write-Host
    
    # Validate payment method
    if ($manualResponse.invoice.payment_method -eq "manual") {
        Write-Host "✅ SUCCESS: Invoice payment_method is correctly set to 'manual'" -ForegroundColor Green
    } else {
        Write-Host "❌ FAILED: Invoice payment_method is '$($manualResponse.invoice.payment_method)', expected 'manual'" -ForegroundColor Red
    }
    
} catch {
    Write-Host "❌ Error in manual payment test:" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "Response body: $responseBody" -ForegroundColor Red
    }
}

Write-Host "`n🎯 Test 2: Midtrans Payment Flow (enable_midtrans = true)" -ForegroundColor Yellow
Write-Host "------------------------------------------------------" -ForegroundColor Yellow

$midtransInvoiceRequest = @{
    booking_id = $bookingId + 1
    tenant_id = $tenantId
    due_date = $dueDate
    notes = "Test Midtrans payment invoice generation"
    items = @(
        @{
            description = "Room rental payment"
            quantity = 1
            unit_price = 750000
            total = 750000
        }
    )
    enable_midtrans = $true
} | ConvertTo-Json -Depth 3

try {
    Write-Host "📤 Sending request to /v1/invoices/generate with enable_midtrans=true..." -ForegroundColor White
    $midtransResponse = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" `
        -Method POST `
        -Headers $headers `
        -Body $midtransInvoiceRequest `
        -TimeoutSec 30
    
    Write-Host "✅ Midtrans Invoice Response:" -ForegroundColor Green
    $midtransResponse | ConvertTo-Json -Depth 5 | Write-Host
    
    # Validate payment method
    if ($midtransResponse.invoice.payment_method -eq "midtrans") {
        Write-Host "✅ SUCCESS: Invoice payment_method is correctly set to 'midtrans'" -ForegroundColor Green
    } else {
        Write-Host "❌ FAILED: Invoice payment_method is '$($midtransResponse.invoice.payment_method)', expected 'midtrans'" -ForegroundColor Red
    }
    
    # Validate Midtrans fields
    if ($midtransResponse.midtrans_redirect_url -or $midtransResponse.midtransRedirectUrl) {
        Write-Host "✅ SUCCESS: Midtrans redirect URL is present" -ForegroundColor Green
    } else {
        Write-Host "⚠️  WARNING: Midtrans redirect URL is missing (this might be expected in test environment)" -ForegroundColor Yellow
    }
    
} catch {
    Write-Host "❌ Error in Midtrans payment test:" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "Response body: $responseBody" -ForegroundColor Red
    }
}

Write-Host "`n🔍 Test Summary" -ForegroundColor Cyan
Write-Host "===============" -ForegroundColor Cyan
Write-Host "This test validates that:" -ForegroundColor White
Write-Host "1. Manual payments (enable_midtrans=false) create invoices with payment_method='manual'" -ForegroundColor White
Write-Host "2. Midtrans payments (enable_midtrans=true) create invoices with payment_method='midtrans'" -ForegroundColor White
Write-Host "3. The generateInvoiceWithMidtrans API correctly handles the enable_midtrans flag" -ForegroundColor White

Write-Host "`n🎉 Fix Implementation Status:" -ForegroundColor Green
Write-Host "✅ Updated UnifiedBookingFlow.jsx to use generateInvoiceWithMidtrans() instead of generateInvoice()" -ForegroundColor Green
Write-Host "✅ Fixed response handling to use midtransRedirectUrl instead of midtrans_payment_url" -ForegroundColor Green
Write-Host "✅ Updated manual payment submission to use createManualPayment() with base64 encoding" -ForegroundColor Green
Write-Host "✅ Added convertFileToBase64 helper function to UnifiedBookingFlow" -ForegroundColor Green

Write-Host "`nTest completed! 🚀" -ForegroundColor Cyan

# Test Payment Flow Fixes with Valid Data

Write-Host "Testing Payment Flow Fixes - Invoice Payment Method Issue" -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan

# Test data - using existing booking and tenant
$tenantId = 1
$bookingId = 1  # Using existing booking
$dueDate = (Get-Date).AddDays(7).ToString("yyyy-MM-ddTHH:mm:ssZ")

# Headers for API requests
$headers = @{
    "Content-Type" = "application/json"
    "Accept" = "application/json"
}

Write-Host "`nTest 1: Manual Payment Flow (enable_midtrans = false)" -ForegroundColor Yellow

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

Write-Host "Sending request to /v1/invoices/generate with enable_midtrans=false..." -ForegroundColor White

try 
{
    $manualResponse = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" -Method POST -Headers $headers -Body $manualInvoiceRequest -TimeoutSec 30
    
    Write-Host "Manual Invoice Response:" -ForegroundColor Green
    $manualResponse | ConvertTo-Json -Depth 5 | Write-Host
    
    # Validate payment method
    if ($manualResponse.invoice.payment_method -eq "manual") 
    {
        Write-Host "✅ SUCCESS: Invoice payment_method is correctly set to 'manual'" -ForegroundColor Green
    } 
    elseif ($manualResponse.invoice.payment_method -eq "midtrans")
    {
        Write-Host "❌ FAILED: Invoice payment_method is 'midtrans', expected 'manual' - THIS IS THE BUG WE FIXED!" -ForegroundColor Red
    }
    else 
    {
        Write-Host "❌ FAILED: Invoice payment_method is '$($manualResponse.invoice.payment_method)', expected 'manual'" -ForegroundColor Red
    }
} 
catch 
{
    Write-Host "Error in manual payment test:" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
}

Write-Host "`nTest 2: Midtrans Payment Flow (enable_midtrans = true)" -ForegroundColor Yellow

# Create a new test request for Midtrans (different booking scenario)
$midtransInvoiceRequest = @{
    booking_id = $bookingId
    tenant_id = $tenantId
    due_date = $dueDate
    notes = "Test Midtrans payment invoice generation"
    items = @(
        @{
            description = "Additional service payment"
            quantity = 1
            unit_price = 750000
            total = 750000
        }
    )
    enable_midtrans = $true
} | ConvertTo-Json -Depth 3

Write-Host "Sending request to /v1/invoices/generate with enable_midtrans=true..." -ForegroundColor White

try 
{
    $midtransResponse = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" -Method POST -Headers $headers -Body $midtransInvoiceRequest -TimeoutSec 30
    
    Write-Host "Midtrans Invoice Response:" -ForegroundColor Green
    $midtransResponse | ConvertTo-Json -Depth 5 | Write-Host
    
    # Validate payment method
    if ($midtransResponse.invoice.payment_method -eq "midtrans") 
    {
        Write-Host "✅ SUCCESS: Invoice payment_method is correctly set to 'midtrans'" -ForegroundColor Green
    } 
    else 
    {
        Write-Host "❌ FAILED: Invoice payment_method is '$($midtransResponse.invoice.payment_method)', expected 'midtrans'" -ForegroundColor Red
    }
    
    # Validate Midtrans fields
    if ($midtransResponse.midtransRedirectUrl -and $midtransResponse.midtransRedirectUrl.Length -gt 0) 
    {
        Write-Host "✅ SUCCESS: Midtrans redirect URL is present: $($midtransResponse.midtransRedirectUrl)" -ForegroundColor Green
    } 
    else 
    {
        Write-Host "⚠️  WARNING: Midtrans redirect URL is missing - check Midtrans configuration" -ForegroundColor Yellow
    }
} 
catch 
{
    Write-Host "Error in Midtrans payment test:" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
}

Write-Host "`nFix Validation Summary" -ForegroundColor Cyan
Write-Host "======================" -ForegroundColor Cyan
Write-Host "Updated UnifiedBookingFlow.jsx to use generateInvoiceWithMidtrans instead of generateInvoice" -ForegroundColor Green
Write-Host "Fixed response handling to use midtransRedirectUrl instead of midtrans_payment_url" -ForegroundColor Green  
Write-Host "Updated manual payment submission to use createManualPayment with base64 encoding" -ForegroundColor Green
Write-Host "Added convertFileToBase64 helper function" -ForegroundColor Green
Write-Host "Added payment_method and receipt_url fields to Invoice proto" -ForegroundColor Green

Write-Host "`nTest completed!" -ForegroundColor Cyan

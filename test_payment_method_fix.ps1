# Test script to verify payment method fix
# This script tests that invoices created with enableMidtrans=true have payment_method="midtrans"

Write-Host "Testing Payment Method Fix..." -ForegroundColor Green

# Test data
$testData = @{
    booking_id = 1
    tenant_id = 1
    due_date = (Get-Date).AddDays(7).ToString("yyyy-MM-ddTHH:mm:ssZ")
    notes = "Test invoice for payment method fix"
    items = @(
        @{
            description = "Room rental"
            quantity = 1
            unit_price = 500000
            total = 500000
        }
    )
    enable_midtrans = $true
} | ConvertTo-Json -Depth 3

Write-Host "Test Data:" -ForegroundColor Yellow
Write-Host $testData

# API endpoint
$uri = "http://localhost:8001/v1/invoices/generate-with-midtrans"

try {
    Write-Host "`nSending request to: $uri" -ForegroundColor Blue
    
    $response = Invoke-RestMethod -Uri $uri -Method POST -Body $testData -ContentType "application/json" -TimeoutSec 30
    
    Write-Host "`nResponse received:" -ForegroundColor Green
    $response | ConvertTo-Json -Depth 3 | Write-Host
    
    # Check if invoice has correct payment method
    if ($response.invoice -and $response.invoice.payment_method) {
        $paymentMethod = $response.invoice.payment_method
        Write-Host "`nPayment Method: $paymentMethod" -ForegroundColor Cyan
        
        if ($paymentMethod -eq "midtrans") {
            Write-Host "✅ SUCCESS: Payment method is correctly set to 'midtrans'" -ForegroundColor Green
        } else {
            Write-Host "❌ FAILED: Payment method is '$paymentMethod', expected 'midtrans'" -ForegroundColor Red
        }
    } else {
        Write-Host "❌ FAILED: No payment_method field found in response" -ForegroundColor Red
    }
    
    # Check if midtrans_payment_id is populated
    if ($response.invoice -and $response.invoice.midtrans_payment_id) {
        $midtransPaymentId = $response.invoice.midtrans_payment_id
        Write-Host "Midtrans Payment ID: $midtransPaymentId" -ForegroundColor Cyan
        
        if ($midtransPaymentId -like "ORDER-*") {
            Write-Host "✅ SUCCESS: Midtrans Payment ID is correctly populated" -ForegroundColor Green
        } else {
            Write-Host "❌ FAILED: Midtrans Payment ID format is incorrect" -ForegroundColor Red
        }
    } else {
        Write-Host "❌ FAILED: No midtrans_payment_id field found in response" -ForegroundColor Red
    }
    
    # Check if Midtrans token is generated
    if ($response.midtransToken -and $response.midtransRedirectUrl) {
        Write-Host "✅ SUCCESS: Midtrans token and redirect URL generated" -ForegroundColor Green
        Write-Host "Token: $($response.midtransToken)" -ForegroundColor Cyan
        Write-Host "Redirect URL: $($response.midtransRedirectUrl)" -ForegroundColor Cyan
    } else {
        Write-Host "❌ FAILED: Midtrans token or redirect URL not generated" -ForegroundColor Red
    }
    
} catch {
    Write-Host "`n❌ ERROR: Failed to make request" -ForegroundColor Red
    Write-Host "Error: $($_.Exception.Message)" -ForegroundColor Red
    
    if ($_.Exception.Response) {
        $statusCode = $_.Exception.Response.StatusCode
        Write-Host "Status Code: $statusCode" -ForegroundColor Red
    }
}

Write-Host "`nTest completed." -ForegroundColor Green

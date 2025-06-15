# Test script to verify the Midtrans payment method fix
# This script tests that invoices created with enableMidtrans=true have payment_method="midtrans"

Write-Host "Testing Midtrans Payment Method Fix..." -ForegroundColor Green
Write-Host "======================================" -ForegroundColor Green

# Load environment variables
. .\Load-Env.ps1

# Test data
$tenantId = 1
$bookingId = 1
$dueDate = (Get-Date).AddDays(7).ToString("yyyy-MM-ddTHH:mm:ssZ")

# Test 1: Create invoice with enableMidtrans=true
Write-Host "`nTest 1: Creating invoice with Midtrans enabled..." -ForegroundColor Yellow

$midtransInvoiceRequest = @{
    booking_id = $bookingId
    tenant_id = $tenantId
    due_date = $dueDate
    notes = "Test invoice with Midtrans integration"
    items = @(
        @{
            description = "Room rental payment"
            quantity = 1
            unit_price = 500000
            total = 500000
        }
    )
    enable_midtrans = $true
} | ConvertTo-Json -Depth 3

Write-Host "Request payload:" -ForegroundColor Cyan
Write-Host $midtransInvoiceRequest

try {
    $response = Invoke-RestMethod -Uri "http://localhost:8080/v1/payments/generate-invoice" `
        -Method POST `
        -ContentType "application/json" `
        -Body $midtransInvoiceRequest

    Write-Host "`nResponse received:" -ForegroundColor Green
    Write-Host ($response | ConvertTo-Json -Depth 4)

    # Check if payment_method is set to "midtrans"
    if ($response.invoice.payment_method -eq "midtrans") {
        Write-Host "`n✓ SUCCESS: Invoice payment_method is correctly set to 'midtrans'" -ForegroundColor Green
    } else {
        Write-Host "`n✗ FAILED: Invoice payment_method is '$($response.invoice.payment_method)', expected 'midtrans'" -ForegroundColor Red
    }

    # Check if midtrans_payment_id is populated
    if ($response.invoice.midtrans_payment_id -and $response.invoice.midtrans_payment_id.Length -gt 0) {
        Write-Host "✓ SUCCESS: midtrans_payment_id is populated: '$($response.invoice.midtrans_payment_id)'" -ForegroundColor Green
    } else {
        Write-Host "✗ FAILED: midtrans_payment_id is null or empty" -ForegroundColor Red
    }

    # Check if Midtrans token is generated
    if ($response.midtrans_token -and $response.midtrans_token.Length -gt 0) {
        Write-Host "✓ SUCCESS: Midtrans token generated: '$($response.midtrans_token)'" -ForegroundColor Green
    } else {
        Write-Host "✗ FAILED: Midtrans token is null or empty" -ForegroundColor Red
    }

    $invoiceId = $response.invoice.invoice_id
    
} catch {
    Write-Host "`n✗ FAILED: Error creating Midtrans invoice: $($_.Exception.Message)" -ForegroundColor Red
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "Response body: $responseBody" -ForegroundColor Red
    }
    exit 1
}

# Test 2: Create invoice with enableMidtrans=false for comparison
Write-Host "`n`nTest 2: Creating invoice with Midtrans disabled..." -ForegroundColor Yellow

$manualInvoiceRequest = @{
    booking_id = $bookingId + 1
    tenant_id = $tenantId
    due_date = $dueDate
    notes = "Test invoice without Midtrans integration"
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
    $response2 = Invoke-RestMethod -Uri "http://localhost:8080/v1/payments/generate-invoice" `
        -Method POST `
        -ContentType "application/json" `
        -Body $manualInvoiceRequest

    Write-Host "`nResponse received:" -ForegroundColor Green
    Write-Host ($response2 | ConvertTo-Json -Depth 4)

    # Check if payment_method is set to "manual"
    if ($response2.invoice.payment_method -eq "manual") {
        Write-Host "`n✓ SUCCESS: Invoice payment_method is correctly set to 'manual'" -ForegroundColor Green
    } else {
        Write-Host "`n✗ FAILED: Invoice payment_method is '$($response2.invoice.payment_method)', expected 'manual'" -ForegroundColor Red
    }

    # Check that midtrans_payment_id is null for manual payment
    if (-not $response2.invoice.midtrans_payment_id -or $response2.invoice.midtrans_payment_id.Length -eq 0) {
        Write-Host "✓ SUCCESS: midtrans_payment_id is correctly null/empty for manual payment" -ForegroundColor Green
    } else {
        Write-Host "✗ FAILED: midtrans_payment_id should be null for manual payment, but got: '$($response2.invoice.midtrans_payment_id)'" -ForegroundColor Red
    }

} catch {
    Write-Host "`n✗ FAILED: Error creating manual invoice: $($_.Exception.Message)" -ForegroundColor Red
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "Response body: $responseBody" -ForegroundColor Red
    }
}

# Test 3: Verify invoice can be retrieved and has correct payment method
if ($invoiceId) {
    Write-Host "`n`nTest 3: Retrieving created invoice to verify persistence..." -ForegroundColor Yellow
    
    try {
        $retrievedInvoice = Invoke-RestMethod -Uri "http://localhost:8080/v1/invoices/$invoiceId" `
            -Method GET

        Write-Host "Retrieved invoice:" -ForegroundColor Green
        Write-Host ($retrievedInvoice | ConvertTo-Json -Depth 4)

        if ($retrievedInvoice.invoice.payment_method -eq "midtrans") {
            Write-Host "`n✓ SUCCESS: Retrieved invoice payment_method is correctly 'midtrans'" -ForegroundColor Green
        } else {
            Write-Host "`n✗ FAILED: Retrieved invoice payment_method is '$($retrievedInvoice.invoice.payment_method)', expected 'midtrans'" -ForegroundColor Red
        }

        if ($retrievedInvoice.invoice.midtrans_payment_id) {
            Write-Host "✓ SUCCESS: Retrieved invoice has midtrans_payment_id: '$($retrievedInvoice.invoice.midtrans_payment_id)'" -ForegroundColor Green
        } else {
            Write-Host "✗ FAILED: Retrieved invoice midtrans_payment_id is missing" -ForegroundColor Red
        }

    } catch {
        Write-Host "`n✗ FAILED: Error retrieving invoice: $($_.Exception.Message)" -ForegroundColor Red
    }
}

Write-Host "`n`nTest completed!" -ForegroundColor Green
Write-Host "==============`n" -ForegroundColor Green

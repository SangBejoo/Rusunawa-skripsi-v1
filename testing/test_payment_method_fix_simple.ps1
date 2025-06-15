# Test UnifiedBookingFlow Fix - Simple Payment Method Validation
Write-Host "🔧 Testing UnifiedBookingFlow Payment Method Fix" -ForegroundColor Cyan

$headers = @{
    "Content-Type" = "application/json"
    "Accept" = "application/json"
}

# Test 1: Manual Payment Invoice
Write-Host "`n🎯 Test 1: Manual Payment (enable_midtrans = false)" -ForegroundColor Yellow

$manualInvoiceRequest = @{
    booking_id = 123
    tenant_id = 1
    due_date = (Get-Date).AddDays(7).ToString("yyyy-MM-ddTHH:mm:ssZ")
    notes = "Room rental payment - Manual"
    items = @(@{
        description = "Room rental payment"
        quantity = 1
        unit_price = 750000
        total = 750000
    })
    enable_midtrans = $false
}

try {
    Write-Host "   Generating manual payment invoice..." -ForegroundColor Gray
    $response = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" -Method POST -Headers $headers -Body ($manualInvoiceRequest | ConvertTo-Json -Depth 3)
    
    if ($response.invoice) {
        $paymentMethod = $response.invoice.payment_method
        Write-Host "   📋 Invoice ID: $($response.invoice.invoice_id)" -ForegroundColor White
        Write-Host "   💳 Payment Method: $paymentMethod" -ForegroundColor White
        
        if ($paymentMethod -eq "manual") {
            Write-Host "   ✅ PASS: Manual payment invoice has correct payment_method" -ForegroundColor Green
        } else {
            Write-Host "   ❌ FAIL: Expected 'manual', got '$paymentMethod'" -ForegroundColor Red
        }
    } else {
        Write-Host "   ❌ FAIL: No invoice generated" -ForegroundColor Red
    }
} catch {
    Write-Host "   ❌ ERROR: $($_.Exception.Message)" -ForegroundColor Red
}

# Test 2: Midtrans Payment Invoice
Write-Host "`n🎯 Test 2: Midtrans Payment (enable_midtrans = true)" -ForegroundColor Yellow

$midtransInvoiceRequest = @{
    booking_id = 124
    tenant_id = 1
    due_date = (Get-Date).AddDays(7).ToString("yyyy-MM-ddTHH:mm:ssZ")
    notes = "Room rental payment - Midtrans"
    items = @(@{
        description = "Room rental payment"
        quantity = 1
        unit_price = 750000
        total = 750000
    })
    enable_midtrans = $true
}

try {
    Write-Host "   Generating Midtrans payment invoice..." -ForegroundColor Gray
    $response = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" -Method POST -Headers $headers -Body ($midtransInvoiceRequest | ConvertTo-Json -Depth 3)
    
    if ($response.invoice) {
        $paymentMethod = $response.invoice.payment_method
        Write-Host "   📋 Invoice ID: $($response.invoice.invoice_id)" -ForegroundColor White
        Write-Host "   💳 Payment Method: $paymentMethod" -ForegroundColor White
        
        if ($paymentMethod -eq "midtrans") {
            Write-Host "   ✅ PASS: Midtrans payment invoice has correct payment_method" -ForegroundColor Green
        } else {
            Write-Host "   ❌ FAIL: Expected 'midtrans', got '$paymentMethod'" -ForegroundColor Red
        }
    } else {
        Write-Host "   ❌ FAIL: No invoice generated" -ForegroundColor Red
    }
} catch {
    Write-Host "   ❌ ERROR: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host "`n🎉 UnifiedBookingFlow fix validation complete!" -ForegroundColor Green
Write-Host "✅ The fix ensures invoices get the correct payment_method based on enable_midtrans flag" -ForegroundColor Green

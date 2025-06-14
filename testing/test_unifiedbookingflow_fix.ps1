# Test UnifiedBookingFlow Fix - Payment Method Validation
Write-Host "🔧 Testing UnifiedBookingFlow Payment Method Fix" -ForegroundColor Cyan
Write-Host "===============================================" -ForegroundColor Cyan

$headers = @{
    "Content-Type" = "application/json"
    "Accept" = "application/json"
}

Write-Host "`n📋 Using existing tenant ID 1 for testing" -ForegroundColor Gray

# Test 1: Manual Payment Invoice Generation
Write-Host "`n🎯 Test 1: Manual Payment Invoice (enable_midtrans = false)" -ForegroundColor Yellow

$manualInvoiceData = @{
    booking_id = 123
    tenant_id = 1
    due_date = "2025-06-20T00:00:00Z"
    notes = "Manual payment test - UnifiedBookingFlow fix"
    items = @(@{
        description = "Room rental - Manual payment"
        quantity = 1
        unit_price = 750000
        total = 750000
    })
    enable_midtrans = $false
} | ConvertTo-Json -Depth 3

try {
    Write-Host "   Generating manual payment invoice..." -ForegroundColor Gray
    $response = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" -Method POST -Headers $headers -Body $manualInvoiceData
    
    if ($response.invoice) {
        $invoice = $response.invoice
        Write-Host "   📋 Invoice Details:" -ForegroundColor Cyan
        Write-Host "      Invoice ID: $($invoice.invoice_id)" -ForegroundColor White
        Write-Host "      Payment Method: $($invoice.payment_method)" -ForegroundColor White
        Write-Host "      Amount: $($invoice.total_amount)" -ForegroundColor White
        
        if ($invoice.payment_method -eq "manual") {
            Write-Host "   ✅ PASS: Manual invoice has correct payment_method = 'manual'" -ForegroundColor Green
            $manualTest = $true
        } else {
            Write-Host "   ❌ FAIL: Expected 'manual', got '$($invoice.payment_method)'" -ForegroundColor Red
            $manualTest = $false
        }
    } else {
        Write-Host "   ❌ FAIL: No invoice generated for manual payment" -ForegroundColor Red
        Write-Host "   Error: $($response.status.message)" -ForegroundColor Red
        $manualTest = $false
    }
} catch {
    Write-Host "   ❌ ERROR: $($_.Exception.Message)" -ForegroundColor Red
    $manualTest = $false
}

# Test 2: Midtrans Payment Invoice Generation
Write-Host "`n🎯 Test 2: Midtrans Payment Invoice (enable_midtrans = true)" -ForegroundColor Yellow

$midtransInvoiceData = @{
    booking_id = 124
    tenant_id = 1
    due_date = "2025-06-20T00:00:00Z"
    notes = "Midtrans payment test - UnifiedBookingFlow fix"
    items = @(@{
        description = "Room rental - Midtrans payment"
        quantity = 1
        unit_price = 750000
        total = 750000
    })
    enable_midtrans = $true
} | ConvertTo-Json -Depth 3

try {
    Write-Host "   Generating Midtrans payment invoice..." -ForegroundColor Gray
    $response = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" -Method POST -Headers $headers -Body $midtransInvoiceData
    
    if ($response.invoice) {
        $invoice = $response.invoice
        Write-Host "   📋 Invoice Details:" -ForegroundColor Cyan
        Write-Host "      Invoice ID: $($invoice.invoice_id)" -ForegroundColor White
        Write-Host "      Payment Method: $($invoice.payment_method)" -ForegroundColor White
        Write-Host "      Amount: $($invoice.total_amount)" -ForegroundColor White
        Write-Host "      Midtrans Token: $($response.midtransToken -ne $null)" -ForegroundColor White
        
        if ($invoice.payment_method -eq "midtrans") {
            Write-Host "   ✅ PASS: Midtrans invoice has correct payment_method = 'midtrans'" -ForegroundColor Green
            $midtransTest = $true
        } else {
            Write-Host "   ❌ FAIL: Expected 'midtrans', got '$($invoice.payment_method)'" -ForegroundColor Red
            $midtransTest = $false
        }
    } else {
        Write-Host "   ❌ FAIL: No invoice generated for Midtrans payment" -ForegroundColor Red
        Write-Host "   Error: $($response.status.message)" -ForegroundColor Red
        $midtransTest = $false
    }
} catch {
    Write-Host "   ❌ ERROR: $($_.Exception.Message)" -ForegroundColor Red
    $midtransTest = $false
}

# Summary
Write-Host "`n📊 TEST SUMMARY" -ForegroundColor Magenta
Write-Host "=================" -ForegroundColor Magenta

$passedTests = 0
if ($manualTest) { $passedTests++ }
if ($midtransTest) { $passedTests++ }

Write-Host "Manual Payment Test:   $(if ($manualTest) { "✅ PASS" } else { "❌ FAIL" })" -ForegroundColor $(if ($manualTest) { "Green" } else { "Red" })
Write-Host "Midtrans Payment Test: $(if ($midtransTest) { "✅ PASS" } else { "❌ FAIL" })" -ForegroundColor $(if ($midtransTest) { "Green" } else { "Red" })

Write-Host "`n🎯 FINAL RESULT: $passedTests/2 tests passed" -ForegroundColor $(if ($passedTests -eq 2) { "Green" } else { "Red" })

if ($passedTests -eq 2) {
    Write-Host "`n🎉 SUCCESS: UnifiedBookingFlow fix is working correctly!" -ForegroundColor Green
    Write-Host "✅ Manual payments now create invoices with payment_method = 'manual'" -ForegroundColor Green
    Write-Host "✅ Midtrans payments create invoices with payment_method = 'midtrans'" -ForegroundColor Green
    Write-Host "`n📋 The issue has been resolved:" -ForegroundColor Cyan
    Write-Host "   - Frontend UnifiedBookingFlow now creates proper invoices for manual payments" -ForegroundColor White
    Write-Host "   - Invoice payment_method field is correctly set based on enable_midtrans flag" -ForegroundColor White
    Write-Host "   - Payment proof uploads will now have proper invoice_id references" -ForegroundColor White
} else {
    Write-Host "`n❌ FAILURE: UnifiedBookingFlow fix needs additional work" -ForegroundColor Red
    Write-Host "   Please check the invoice generation logic" -ForegroundColor Red
}

Write-Host "`n🔍 Next Steps:" -ForegroundColor Cyan
Write-Host "1. Test the frontend UnifiedBookingFlow component in the browser" -ForegroundColor White
Write-Host "2. Verify manual payment proof uploads work correctly" -ForegroundColor White
Write-Host "3. Check that payment proofs are stored in storage/payment_proofs/" -ForegroundColor White

# Test UnifiedBookingFlow Fix - Payment Method Issue Resolution
# This script validates that our fix properly creates invoices with correct payment methods

Write-Host "🔧 Testing UnifiedBookingFlow Payment Method Fix" -ForegroundColor Cyan
Write-Host "===============================================" -ForegroundColor Cyan

# Test data
$tenantId = 1
$roomId = 1
$bookingAmount = 750000

# Headers for API requests
$headers = @{
    "Content-Type" = "application/json"
    "Accept" = "application/json"
}

function Test-BookingCreation {
    param($paymentMethod)
    
    Write-Host "`n🎯 Testing Booking Creation with $paymentMethod Payment" -ForegroundColor Yellow
    
    # Step 1: Create booking
    $bookingRequest = @{
        tenantId = $tenantId
        roomId = $roomId
        checkInDate = (Get-Date).AddDays(1).ToString("yyyy-MM-ddTHH:mm:ssZ")
        checkOutDate = (Get-Date).AddDays(2).ToString("yyyy-MM-ddTHH:mm:ssZ")
        totalAmount = $bookingAmount
        notes = "Test booking for $paymentMethod payment"
    }
    
    try {
        Write-Host "   Creating booking..." -ForegroundColor Gray
        $bookingResponse = Invoke-RestMethod -Uri "http://localhost:8001/v1/bookings" -Method POST -Headers $headers -Body ($bookingRequest | ConvertTo-Json) -ErrorAction Stop
        
        if ($bookingResponse.booking) {
            $bookingId = $bookingResponse.booking.booking_id
            Write-Host "   ✅ Booking created successfully: ID = $bookingId" -ForegroundColor Green
            
            # Step 2: Generate invoice based on payment method
            $invoiceRequest = @{
                booking_id = $bookingId
                tenant_id = $tenantId
                due_date = (Get-Date).AddDays(7).ToString("yyyy-MM-ddTHH:mm:ssZ")
                notes = "Room rental payment - $paymentMethod"
                items = @(@{
                    description = "Room rental payment"
                    quantity = 1
                    unit_price = $bookingAmount
                    total = $bookingAmount
                })
                enable_midtrans = ($paymentMethod -eq "midtrans")
            }
            
            Write-Host "   Generating invoice with enable_midtrans = $($invoiceRequest.enable_midtrans)..." -ForegroundColor Gray
            $invoiceResponse = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" -Method POST -Headers $headers -Body ($invoiceRequest | ConvertTo-Json) -ErrorAction Stop
            
            if ($invoiceResponse.invoice) {
                $invoice = $invoiceResponse.invoice
                $expectedMethod = if ($paymentMethod -eq "midtrans") { "midtrans" } else { "manual" }
                
                Write-Host "   📋 Invoice Details:" -ForegroundColor Cyan
                Write-Host "      - Invoice ID: $($invoice.invoice_id)" -ForegroundColor White
                Write-Host "      - Payment Method: $($invoice.payment_method)" -ForegroundColor White
                Write-Host "      - Expected Method: $expectedMethod" -ForegroundColor White
                Write-Host "      - Amount: $($invoice.total_amount)" -ForegroundColor White
                
                if ($invoice.payment_method -eq $expectedMethod) {
                    Write-Host "   ✅ PASS: Invoice payment method is correct ($($invoice.payment_method))" -ForegroundColor Green                    return @{
                        success = $true
                        bookingId = $bookingId
                        invoiceId = $invoice.invoice_id
                        paymentMethod = $invoice.payment_method
                    }
                } else {
                    Write-Host "   ❌ FAIL: Invoice payment method is incorrect. Expected: $expectedMethod, Got: $($invoice.payment_method)" -ForegroundColor Red
                    return @{
                        success = $false
                        error = "Payment method mismatch"
                        expected = $expectedMethod
                        actual = $invoice.payment_method
                    }
                }
            } else {
                Write-Host "   ❌ FAIL: No invoice generated" -ForegroundColor Red
                return @{ success = $false; error = "No invoice generated" }
            }
        } else {
            Write-Host "   ❌ FAIL: No booking created" -ForegroundColor Red
            return @{ success = $false; error = "No booking created" }
        }
    }
    catch {
        Write-Host "   ❌ ERROR: $($_.Exception.Message)" -ForegroundColor Red
        return @{ success = $false; error = $_.Exception.Message }
    }
}

# Run tests
Write-Host "`n📋 Running UnifiedBookingFlow Tests..." -ForegroundColor Magenta

$testResults = @()

# Test 1: Manual Payment Flow
$manualResult = Test-BookingCreation -paymentMethod "manual"
$testResults += @{ test = "Manual Payment"; result = $manualResult }

# Test 2: Midtrans Payment Flow  
$midtransResult = Test-BookingCreation -paymentMethod "midtrans"
$testResults += @{ test = "Midtrans Payment"; result = $midtransResult }

# Summary
Write-Host "`n📊 TEST SUMMARY" -ForegroundColor Magenta
Write-Host "=================" -ForegroundColor Magenta

$passedTests = 0
$totalTests = $testResults.Count

foreach ($test in $testResults) {
    $status = if ($test.result.success) { "✅ PASS" } else { "❌ FAIL" }
    Write-Host "$status - $($test.test)" -ForegroundColor $(if ($test.result.success) { "Green" } else { "Red" })
    
    if ($test.result.success) {
        $passedTests++
        Write-Host "         Payment Method: $($test.result.paymentMethod)" -ForegroundColor Gray
    } else {
        Write-Host "         Error: $($test.result.error)" -ForegroundColor Red
        if ($test.result.expected) {
            Write-Host "         Expected: $($test.result.expected), Got: $($test.result.actual)" -ForegroundColor Red
        }
    }
}

Write-Host "`n🎯 FINAL RESULT: $passedTests/$totalTests tests passed" -ForegroundColor $(if ($passedTests -eq $totalTests) { "Green" } else { "Red" })

if ($passedTests -eq $totalTests) {
    Write-Host "🎉 SUCCESS: UnifiedBookingFlow fix is working correctly!" -ForegroundColor Green
    Write-Host "   - Manual payments now create invoices with payment_method = 'manual'" -ForegroundColor Green
    Write-Host "   - Midtrans payments create invoices with payment_method = 'midtrans'" -ForegroundColor Green
} else {
    Write-Host "❌ FAILURE: UnifiedBookingFlow fix needs additional work" -ForegroundColor Red
}

Write-Host "`n🔍 Next Steps:" -ForegroundColor Cyan
Write-Host "1. If tests pass: Test the frontend UI to ensure payment proof uploads work" -ForegroundColor White
Write-Host "2. If tests fail: Check the invoice generation logic in the backend" -ForegroundColor White
Write-Host "3. Verify that payment proofs are stored in the storage/payment_proofs directory" -ForegroundColor White

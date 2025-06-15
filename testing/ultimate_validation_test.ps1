# Ultimate Payment Method Assignment Test
# Create real booking, then test payment method assignment

Write-Host "=== ULTIMATE VALIDATION: REAL DATA TEST ===" -ForegroundColor Green

# Step 1: Create a booking to get a valid booking_id
Write-Host "`nStep 1: Creating a valid booking..." -ForegroundColor Cyan

$bookingPayload = @{
    tenant_id = 1
    room_id = 1
    check_in_date = "2025-12-20T14:00:00Z"
    check_out_date = "2025-12-25T12:00:00Z"
    notes = "Test booking for payment method validation"
} | ConvertTo-Json -Depth 2

try {
    Write-Host "Creating booking..." -ForegroundColor Yellow
    $bookingResponse = Invoke-WebRequest -Uri "http://localhost:8001/v1/bookings" `
        -Method POST -ContentType "application/json" -Body $bookingPayload
    
    $bookingResult = $bookingResponse.Content | ConvertFrom-Json
    Write-Host "Booking Response:" -ForegroundColor Green
    Write-Host ($bookingResult | ConvertTo-Json -Depth 3) -ForegroundColor Gray
    
    if ($bookingResult.booking -and $bookingResult.booking.bookingId) {
        $validBookingId = $bookingResult.booking.bookingId
        Write-Host "✓ Booking created successfully with ID: $validBookingId" -ForegroundColor Green
    } else {
        Write-Host "❌ Failed to create booking" -ForegroundColor Red
        Write-Host ($bookingResult | ConvertTo-Json -Depth 3) -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "❌ Error creating booking: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

# Step 2: Test payment method assignment with valid booking
Write-Host "`nStep 2: Testing payment method assignment with valid booking..." -ForegroundColor Cyan

function Test-PaymentMethodLogic {
    param(
        [int]$BookingId,
        [bool]$EnableMidtrans,
        [string]$ExpectedMethod
    )
    
    $methodName = if ($EnableMidtrans) { "Midtrans" } else { "Manual" }
    Write-Host "`n  Testing $methodName payment method..." -ForegroundColor Yellow
    
    $invoicePayload = @{
        booking_id = $BookingId
        tenant_id = 1
        due_date = "2025-12-31T23:59:59Z"
        notes = "Testing $methodName payment method assignment"
        enable_midtrans = $EnableMidtrans
        items = @(
            @{
                description = "Room rental payment - $methodName test"
                quantity = 1
                unit_price = 500000
                total = 500000
            }
        )
    } | ConvertTo-Json -Depth 3
    
    try {
        Write-Host "    Payload: enable_midtrans = $EnableMidtrans" -ForegroundColor Gray
        
        $response = Invoke-WebRequest -Uri "http://localhost:8001/v1/invoices/generate" `
            -Method POST -ContentType "application/json" -Body $invoicePayload
        
        $result = $response.Content | ConvertFrom-Json
        
        Write-Host "    Status Code: $($response.StatusCode)" -ForegroundColor Green
        
        if ($result.status.status -eq "error") {
            Write-Host "    API Error: $($result.status.message)" -ForegroundColor Red
            return $false
        }
        
        if ($result.invoice -and $result.invoice.payment_method) {
            $actualMethod = $result.invoice.payment_method
            Write-Host "    Payment Method: '$actualMethod'" -ForegroundColor Cyan
            
            if ($actualMethod -eq $ExpectedMethod) {
                Write-Host "    ✓ CORRECT: Payment method = '$ExpectedMethod'" -ForegroundColor Green
                
                # Also check Midtrans-specific fields
                if ($EnableMidtrans) {
                    $midtransId = $result.invoice.midtrans_payment_id
                    Write-Host "    Midtrans Payment ID: '$midtransId'" -ForegroundColor Cyan
                    if ($midtransId -and $midtransId.Length -gt 0) {
                        Write-Host "    ✓ CORRECT: Midtrans Payment ID populated" -ForegroundColor Green
                    } else {
                        Write-Host "    ⚠ WARNING: Midtrans Payment ID not populated" -ForegroundColor Yellow
                    }
                }
                
                return $true
            } else {
                Write-Host "    ❌ WRONG: Expected '$ExpectedMethod', got '$actualMethod'" -ForegroundColor Red
                return $false
            }
        } else {
            Write-Host "    ❌ ERROR: No invoice or payment_method in response" -ForegroundColor Red
            Write-Host "    Response: $($result | ConvertTo-Json -Depth 2)" -ForegroundColor Gray
            return $false
        }
        
    } catch {
        Write-Host "    ❌ Request failed: $($_.Exception.Message)" -ForegroundColor Red
        return $false
    }
}

# Run the definitive tests
Write-Host "`n" + "="*70 -ForegroundColor Green
Write-Host "RUNNING DEFINITIVE PAYMENT METHOD ASSIGNMENT TESTS" -ForegroundColor Green
Write-Host "="*70 -ForegroundColor Green

$midtransTest = Test-PaymentMethodLogic -BookingId $validBookingId -EnableMidtrans $true -ExpectedMethod "midtrans"
$manualTest = Test-PaymentMethodLogic -BookingId $validBookingId -EnableMidtrans $false -ExpectedMethod "manual"

# Final intellectual sparring verdict
Write-Host "`n" + "="*70 -ForegroundColor Green
Write-Host "🎯 INTELLECTUAL SPARRING CHALLENGE: FINAL VERDICT" -ForegroundColor Green
Write-Host "="*70 -ForegroundColor Green

Write-Host "Test Results:" -ForegroundColor Cyan
Write-Host "  Midtrans Test (enable_midtrans=true):  $(if ($midtransTest) { '✓ PASS' } else { '❌ FAIL' })" -ForegroundColor $(if ($midtransTest) { 'Green' } else { 'Red' })
Write-Host "  Manual Test (enable_midtrans=false):   $(if ($manualTest) { '✓ PASS' } else { '❌ FAIL' })" -ForegroundColor $(if ($manualTest) { 'Green' } else { 'Red' })

Write-Host "`nConclusion:" -ForegroundColor Yellow

if ($midtransTest -and $manualTest) {
    Write-Host "🎉 BACKEND PAYMENT METHOD LOGIC IS WORKING CORRECTLY!" -ForegroundColor Green
    Write-Host ""
    Write-Host "The backend properly assigns:" -ForegroundColor Green
    Write-Host "  • payment_method = 'midtrans' when enable_midtrans = true" -ForegroundColor Green
    Write-Host "  • payment_method = 'manual' when enable_midtrans = false" -ForegroundColor Green
    Write-Host ""
    Write-Host "YOUR INITIAL CHALLENGE IS DEBUNKED!" -ForegroundColor Green
    Write-Host "The backend logic is correctly implemented." -ForegroundColor Green
    Write-Host "The issue you reported was likely due to:" -ForegroundColor Yellow
    Write-Host "  1. Frontend not setting enable_midtrans correctly" -ForegroundColor Yellow
    Write-Host "  2. Test data issues (non-existent booking/tenant IDs)" -ForegroundColor Yellow
    Write-Host "  3. Testing methodology problems" -ForegroundColor Yellow
    
} elseif ($midtransTest -xor $manualTest) {
    Write-Host "⚠️ PARTIAL FUNCTIONALITY DETECTED" -ForegroundColor Yellow
    Write-Host "One payment method works, the other doesn't." -ForegroundColor Yellow
    Write-Host "This suggests a specific issue with one code path." -ForegroundColor Yellow
    
} else {
    Write-Host "❌ BACKEND LOGIC CONFIRMED BROKEN" -ForegroundColor Red
    Write-Host "Both payment method assignments failed." -ForegroundColor Red
    Write-Host "YOUR INITIAL SUSPICION WAS CORRECT!" -ForegroundColor Red
    Write-Host "The backend payment method assignment logic needs fixing." -ForegroundColor Red
}

Write-Host "`n🏁 Intellectual sparring challenge complete!" -ForegroundColor Cyan

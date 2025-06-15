# Test script to verify duplicate payment prevention logic
# This tests the actual API endpoints and the logic used in the frontend

Write-Host "=== Testing Duplicate Payment Prevention Logic ===" -ForegroundColor Cyan
Write-Host ""

# Test configuration
$BASE_URL = "http://localhost:8001/v1"
$TENANT_ID = 1
$INVOICE_ID = 4  # Invoice with existing pending payment

try {
    Write-Host "1. Fetching tenant payments to verify current state..." -ForegroundColor Yellow
    $paymentsResponse = Invoke-RestMethod -Uri "$BASE_URL/tenants/$TENANT_ID/payments" -Method GET
    
    Write-Host "   Total payments found: $($paymentsResponse.payments.Count)" -ForegroundColor Green
    
    # Filter for payments related to our test invoice
    $invoicePayments = $paymentsResponse.payments | Where-Object { $_.invoiceId -eq $INVOICE_ID }
    Write-Host "   Payments for invoice $INVOICE_ID`: $($invoicePayments.Count)" -ForegroundColor Green
    
    # Filter for pending manual payments for this invoice
    $pendingManualPayments = $invoicePayments | Where-Object { 
        $_.status -eq "pending" -and $_.paymentMethod -eq "manual" 
    }
    
    Write-Host "   Pending manual payments for invoice $INVOICE_ID`: $($pendingManualPayments.Count)" -ForegroundColor Green
    
    if ($pendingManualPayments.Count -gt 0) {
        Write-Host "   ✓ DUPLICATE PREVENTION SHOULD TRIGGER" -ForegroundColor Red
        Write-Host "   Found pending manual payment(s):" -ForegroundColor Red
        
        foreach ($payment in $pendingManualPayments) {
            Write-Host "     - Payment ID: $($payment.paymentId)" -ForegroundColor Red
            Write-Host "     - Amount: $($payment.amount)" -ForegroundColor Red
            Write-Host "     - Status: $($payment.status)" -ForegroundColor Red
            Write-Host "     - Method: $($payment.paymentMethod)" -ForegroundColor Red
            Write-Host "     - Created: $($payment.createdAt)" -ForegroundColor Red
            Write-Host "     - Notes: $($payment.notes)" -ForegroundColor Red
            
            if ($payment.paymentProof) {
                Write-Host "     - Has Payment Proof: Yes (File: $($payment.paymentProof.fileName))" -ForegroundColor Red
            }
            Write-Host ""
        }
    } else {
        Write-Host "   ✓ NO DUPLICATE PREVENTION NEEDED" -ForegroundColor Green
        Write-Host "   No pending manual payments found for this invoice." -ForegroundColor Green
    }
    
    Write-Host ""
    Write-Host "2. Testing the exact logic used in checkPendingManualPayments..." -ForegroundColor Yellow
    
    # Simulate the frontend logic
    $allPayments = $paymentsResponse.payments
    $filteredPayments = @()
    
    foreach ($payment in $allPayments) {
        $matchesInvoice = $payment.invoiceId -eq $INVOICE_ID
        $isPending = $payment.status -eq "pending"
        $isManual = $payment.paymentMethod -eq "manual"
        
        Write-Host "   Checking payment $($payment.paymentId): invoice=$($payment.invoiceId), status=$($payment.status), method=$($payment.paymentMethod)" -ForegroundColor Gray
        Write-Host "   Matches: invoice=$matchesInvoice, pending=$isPending, manual=$isManual" -ForegroundColor Gray
        
        if ($matchesInvoice -and $isPending -and $isManual) {
            $filteredPayments += $payment
        }
    }
    
    $result = @{
        hasPendingPayments = $filteredPayments.Count -gt 0
        pendingPayments = $filteredPayments
        total = $filteredPayments.Count
    }
    
    Write-Host ""
    Write-Host "3. Frontend Logic Result:" -ForegroundColor Yellow
    Write-Host "   hasPendingPayments: $($result.hasPendingPayments)" -ForegroundColor Green
    Write-Host "   total: $($result.total)" -ForegroundColor Green
    
    if ($result.hasPendingPayments) {
        Write-Host ""
        Write-Host "   🚫 DUPLICATE PREVENTION ACTIVE" -ForegroundColor Red
        Write-Host "   - Payment form should show warning" -ForegroundColor Red
        Write-Host "   - Payment actions should be disabled" -ForegroundColor Red
        Write-Host "   - User should see pending payment info" -ForegroundColor Red
    } else {
        Write-Host ""
        Write-Host "   ✅ PAYMENT ALLOWED" -ForegroundColor Green
        Write-Host "   - User can submit new payment" -ForegroundColor Green
        Write-Host "   - No duplicate prevention needed" -ForegroundColor Green
    }
    
    Write-Host ""
    Write-Host "4. Testing with a different invoice (should allow payment)..." -ForegroundColor Yellow
    $testInvoiceId = 999  # Non-existent invoice
    
    $testFiltered = $allPayments | Where-Object { 
        $_.invoiceId -eq $testInvoiceId -and $_.status -eq "pending" -and $_.paymentMethod -eq "manual" 
    }
    
    Write-Host "   Pending manual payments for invoice $testInvoiceId`: $($testFiltered.Count)" -ForegroundColor Green
    
    if ($testFiltered.Count -eq 0) {
        Write-Host "   ✅ Correctly allows payment for invoice without pending payments" -ForegroundColor Green
    } else {
        Write-Host "   ❌ Unexpected result for test invoice" -ForegroundColor Red
    }
    
} catch {
    Write-Host "❌ Error testing API: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Make sure the server is running on $BASE_URL" -ForegroundColor Red
}

Write-Host ""
Write-Host "=== Test Complete ===" -ForegroundColor Cyan

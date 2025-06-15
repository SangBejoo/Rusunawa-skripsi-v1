#!/usr/bin/env pwsh

# Debug script to test duplicate payment prevention logic
# This script tests the actual API endpoints to understand the data structure

Write-Host "=== DUPLICATE PAYMENT PREVENTION DEBUG SCRIPT ===" -ForegroundColor Green
Write-Host ""

# Configuration
$API_BASE = "http://localhost:8001/v1"
$TENANT_ID = 1
$INVOICE_ID = 4  # From your example

Write-Host "Testing API endpoints for tenant $TENANT_ID, invoice $INVOICE_ID" -ForegroundColor Yellow
Write-Host ""

# Test 1: Check tenant invoices endpoint
Write-Host "1. Testing /tenants/$TENANT_ID/invoices" -ForegroundColor Cyan
try {
    $invoicesResponse = Invoke-RestMethod -Uri "$API_BASE/tenants/$TENANT_ID/invoices" -Method GET -Headers @{
        "Content-Type" = "application/json"
        "Accept" = "application/json"
    }
    
    Write-Host "✓ Successfully fetched tenant invoices" -ForegroundColor Green
    Write-Host "Found $($invoicesResponse.invoices.Count) invoices" -ForegroundColor White
    
    # Check specific invoice
    $targetInvoice = $invoicesResponse.invoices | Where-Object { $_.invoiceId -eq $INVOICE_ID }    if ($targetInvoice) {
        Write-Host "✓ Found target invoice $INVOICE_ID" -ForegroundColor Green
        Write-Host "   Status: $($targetInvoice.status)" -ForegroundColor White
        Write-Host "   Payments array length: $($targetInvoice.payments.Count)" -ForegroundColor White
        
        if ($targetInvoice.payments.Count -gt 0) {
            Write-Host "   Payments:" -ForegroundColor White
            foreach ($payment in $targetInvoice.payments) {
                Write-Host "     - ID: $($payment.id), Status: $($payment.status), Method: $($payment.paymentMethod)" -ForegroundColor Gray
            }
        } else {
            Write-Host "   No payments in payments array" -ForegroundColor Yellow
        }
    } else {
        Write-Host "✗ Target invoice $INVOICE_ID not found" -ForegroundColor Red
    }
} catch {
    Write-Host "✗ Failed to fetch tenant invoices: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host ""

# Test 2: Check tenant payments endpoint
Write-Host "2. Testing /tenants/$TENANT_ID/payments" -ForegroundColor Cyan
try {
    $paymentsResponse = Invoke-RestMethod -Uri "$API_BASE/tenants/$TENANT_ID/payments" -Method GET -Headers @{
        "Content-Type" = "application/json"
        "Accept" = "application/json"
    }
    
    Write-Host "✓ Successfully fetched tenant payments" -ForegroundColor Green
    Write-Host "Found $($paymentsResponse.payments.Count) payments" -ForegroundColor White
    
    # Check for payments related to our invoice
    $invoicePayments = $paymentsResponse.payments | Where-Object { 
        $_.invoiceId -eq $INVOICE_ID -or $_.invoice_id -eq $INVOICE_ID 
    }
    
    if ($invoicePayments.Count -gt 0) {
        Write-Host "✓ Found $($invoicePayments.Count) payments for invoice $INVOICE_ID" -ForegroundColor Green
        foreach ($payment in $invoicePayments) {
            Write-Host "   - ID: $($payment.id), Status: $($payment.status), Method: $($payment.paymentMethod -or $payment.payment_method)" -ForegroundColor White
        }
        
        # Check for pending manual payments
        $pendingManual = $invoicePayments | Where-Object {
            ($_.status -eq "pending" -or $_.status -eq "waiting_approval") -and
            ($_.paymentMethod -eq "manual" -or $_.payment_method -eq "manual")
        }
        
        if ($pendingManual.Count -gt 0) {
            Write-Host "⚠️  Found $($pendingManual.Count) pending manual payments!" -ForegroundColor Yellow
            foreach ($payment in $pendingManual) {
                Write-Host "     - Payment ID: $($payment.id), Created: $($payment.createdAt)" -ForegroundColor Yellow
            }
        } else {
            Write-Host "✓ No pending manual payments found" -ForegroundColor Green
        }
    } else {
        Write-Host "   No payments found for invoice $INVOICE_ID" -ForegroundColor Gray
    }
} catch {
    Write-Host "✗ Failed to fetch tenant payments: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host ""

# Test 3: Check the old endpoint that was causing 404
Write-Host "3. Testing /invoices/$INVOICE_ID/payments/pending (this should fail)" -ForegroundColor Cyan
try {
    $pendingResponse = Invoke-RestMethod -Uri "$API_BASE/invoices/$INVOICE_ID/payments/pending" -Method GET -Headers @{
        "Content-Type" = "application/json"
        "Accept" = "application/json"
    }
    
    Write-Host "⚠️  Unexpectedly succeeded - this endpoint exists!" -ForegroundColor Yellow
    Write-Host "Response: $($pendingResponse | ConvertTo-Json -Depth 2)" -ForegroundColor White
} catch {
    Write-Host "✓ Expected 404: $($_.Exception.Message)" -ForegroundColor Green
}

Write-Host ""

# Test 4: Create a test manual payment to see the structure
Write-Host "4. Testing manual payment creation (for structure analysis)" -ForegroundColor Cyan
$testPaymentData = @{
    tenantId = $TENANT_ID
    invoiceId = $INVOICE_ID
    amount = 100000
    paymentMethod = "manual"
    notes = "Test payment for duplicate prevention analysis"
    paymentProof = @{
        fileName = "test_receipt.jpg"
        fileContent = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="
        fileType = "image/jpeg"
    }
} | ConvertTo-Json -Depth 3

Write-Host "Payment data structure:" -ForegroundColor White
Write-Host $testPaymentData -ForegroundColor Gray

try {
    $createResponse = Invoke-RestMethod -Uri "$API_BASE/payments/manual" -Method POST -Headers @{
        "Content-Type" = "application/json"
        "Accept" = "application/json"
    } -Body $testPaymentData
    
    Write-Host "✓ Successfully created test payment" -ForegroundColor Green
    Write-Host "Payment ID: $($createResponse.payment.id)" -ForegroundColor White
    Write-Host "Status: $($createResponse.payment.status)" -ForegroundColor White
    
    # Now re-test the detection logic
    Write-Host ""
    Write-Host "5. Re-testing detection after payment creation" -ForegroundColor Cyan
    
    $paymentsRecheck = Invoke-RestMethod -Uri "$API_BASE/tenants/$TENANT_ID/payments" -Method GET -Headers @{
        "Content-Type" = "application/json"
        "Accept" = "application/json"
    }
    
    $newInvoicePayments = $paymentsRecheck.payments | Where-Object { 
        $_.invoiceId -eq $INVOICE_ID -or $_.invoice_id -eq $INVOICE_ID 
    }
    
    $newPendingManual = $newInvoicePayments | Where-Object {
        ($_.status -eq "pending" -or $_.status -eq "waiting_approval") -and
        ($_.paymentMethod -eq "manual" -or $_.payment_method -eq "manual")
    }
    
    if ($newPendingManual.Count -gt 0) {
        Write-Host "✓ Duplicate prevention should now trigger!" -ForegroundColor Green
        Write-Host "Found $($newPendingManual.Count) pending manual payments" -ForegroundColor Green
    } else {
        Write-Host "✗ No pending manual payments detected after creation" -ForegroundColor Red
    }
    
} catch {
    Write-Host "✗ Failed to create test payment: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "This might be due to missing auth or endpoint not available" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "=== SUMMARY ===" -ForegroundColor Green
Write-Host "Based on this test, the duplicate prevention logic should:" -ForegroundColor White
Write-Host "1. Use /tenants/{tenantId}/invoices to check invoice.payments array" -ForegroundColor White
Write-Host "2. Fallback to /tenants/{tenantId}/payments and filter by invoiceId" -ForegroundColor White
Write-Host "3. Look for status='pending' AND paymentMethod='manual'" -ForegroundColor White
Write-Host "4. Avoid the non-existent /invoices/{id}/payments/pending endpoint" -ForegroundColor White
Write-Host ""

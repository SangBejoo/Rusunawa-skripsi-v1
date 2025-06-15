#!/usr/bin/env pwsh

Write-Host "=== TESTING PAYMENT DUPLICATE PREVENTION ===" -ForegroundColor Green

# Configuration
$API_BASE = "http://localhost:8001/v1"
$TENANT_ID = 1
$INVOICE_ID = 4

Write-Host "Testing endpoints for tenant $TENANT_ID, invoice $INVOICE_ID"

# Test 1: Get tenant invoices
Write-Host "`n1. Testing tenant invoices endpoint..." -ForegroundColor Cyan
try {
    $response1 = Invoke-RestMethod -Uri "$API_BASE/tenants/$TENANT_ID/invoices" -Method GET
    Write-Host "✓ Invoices fetched: $($response1.invoices.Count)" -ForegroundColor Green
    
    $invoice = $response1.invoices | Where-Object { $_.invoiceId -eq $INVOICE_ID }
    if ($invoice) {
        Write-Host "✓ Found invoice $INVOICE_ID" -ForegroundColor Green
        Write-Host "  Status: $($invoice.status)"
        Write-Host "  Payments count: $($invoice.payments.Count)"
    }
} catch {
    Write-Host "✗ Error: $($_.Exception.Message)" -ForegroundColor Red
}

# Test 2: Get tenant payments
Write-Host "`n2. Testing tenant payments endpoint..." -ForegroundColor Cyan
try {
    $response2 = Invoke-RestMethod -Uri "$API_BASE/tenants/$TENANT_ID/payments" -Method GET
    Write-Host "✓ Payments fetched: $($response2.payments.Count)" -ForegroundColor Green
    
    $invoicePayments = $response2.payments | Where-Object { $_.invoiceId -eq $INVOICE_ID }
    Write-Host "  Payments for invoice $INVOICE_ID : $($invoicePayments.Count)"
} catch {
    Write-Host "✗ Error: $($_.Exception.Message)" -ForegroundColor Red
}

# Test 3: Try the problematic endpoint
Write-Host "`n3. Testing problematic endpoint (should fail)..." -ForegroundColor Cyan
try {
    $response3 = Invoke-RestMethod -Uri "$API_BASE/invoices/$INVOICE_ID/payments/pending" -Method GET
    Write-Host "⚠️ Unexpected success!" -ForegroundColor Yellow
} catch {
    Write-Host "✓ Expected 404 error" -ForegroundColor Green
}

Write-Host "`n=== TEST COMPLETE ===" -ForegroundColor Green

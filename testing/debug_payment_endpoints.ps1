# Debug Payment Endpoints Script
# PowerShell script to test actual available endpoints

Write-Host "=== Payment System Debug - Real API Testing ===" -ForegroundColor Green
Write-Host ""

# Configuration
$BASE_URL = "http://localhost:8001/v1"
$TENANT_ID = 1  # Change this to your actual tenant ID
$TOKEN = "your_test_token_here"  # Replace with actual token

$headers = @{
    "Authorization" = "Bearer $TOKEN"
    "Content-Type" = "application/json"
}

Write-Host "Testing available payment endpoints..." -ForegroundColor Yellow
Write-Host ""

# Test 1: Get tenant invoices (we know this works)
Write-Host "1. Testing GET /tenants/${TENANT_ID}/invoices" -ForegroundColor Cyan
try {
    $invoicesResponse = Invoke-RestMethod -Uri "$BASE_URL/tenants/$TENANT_ID/invoices" -Method GET -Headers $headers
    Write-Host "✓ Success - Found $($invoicesResponse.invoices.Count) invoices" -ForegroundColor Green
    
    # Show invoice structure
    if ($invoicesResponse.invoices.Count -gt 0) {
        $firstInvoice = $invoicesResponse.invoices[0]
        Write-Host "Sample invoice structure:" -ForegroundColor Gray
        Write-Host "  - Invoice ID: $($firstInvoice.invoiceId)" -ForegroundColor Gray
        Write-Host "  - Status: $($firstInvoice.status)" -ForegroundColor Gray
        Write-Host "  - Payment Status: '$($firstInvoice.paymentStatus)'" -ForegroundColor Gray
        Write-Host "  - Payments Array Length: $($firstInvoice.payments.Count)" -ForegroundColor Gray
    }
}
catch {
    Write-Host "✗ Error: $($_.Exception.Message)" -ForegroundColor Red
}
Write-Host ""

# Test 2: Get tenant payments (check if this exists)
Write-Host "2. Testing GET /tenants/${TENANT_ID}/payments" -ForegroundColor Cyan
try {
    $paymentsResponse = Invoke-RestMethod -Uri "$BASE_URL/tenants/$TENANT_ID/payments" -Method GET -Headers $headers
    Write-Host "✓ Success - Found payments endpoint" -ForegroundColor Green
    Write-Host "Response structure:" -ForegroundColor Gray
    Write-Host ($paymentsResponse | ConvertTo-Json -Depth 2) -ForegroundColor Gray
}
catch {
    Write-Host "✗ Error: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "This endpoint may not exist" -ForegroundColor Yellow
}
Write-Host ""

# Test 3: Try alternative payment endpoints
$alternativeEndpoints = @(
    "/payments?tenantId=$TENANT_ID",
    "/payments/tenant/$TENANT_ID",
    "/tenant/$TENANT_ID/payments"
)

Write-Host "3. Testing alternative payment endpoints..." -ForegroundColor Cyan
foreach ($endpoint in $alternativeEndpoints) {
    Write-Host "Testing: $endpoint" -ForegroundColor Gray
    try {
        $response = Invoke-RestMethod -Uri "$BASE_URL$endpoint" -Method GET -Headers $headers
        Write-Host "✓ Success for $endpoint" -ForegroundColor Green
        break
    }
    catch {
        Write-Host "✗ $endpoint not available" -ForegroundColor Red
    }
}
Write-Host ""

# Test 4: Check what happens when we create a manual payment
Write-Host "4. Testing manual payment creation..." -ForegroundColor Cyan
$manualPaymentData = @{
    tenantId = $TENANT_ID
    invoiceId = 4  # Use the invoice ID from your example
    amount = 100000  # Small test amount
    paymentChannel = "bank_transfer"
    notes = "Test payment for duplicate prevention"
    bankName = "Test Bank"
    accountNumber = "1234567890"
    accountHolderName = "Test User"
    transferDate = (Get-Date).ToString("yyyy-MM-ddTHH:mm:ssZ")
    fileName = "test_proof.jpg"
    fileType = "image/jpeg"
    imageContent = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="
    contentEncoding = "base64"
} | ConvertTo-Json

try {
    $createResponse = Invoke-RestMethod -Uri "$BASE_URL/payments/manual" -Method POST -Headers $headers -Body $manualPaymentData
    Write-Host "✓ Manual payment created successfully" -ForegroundColor Green
    Write-Host "Payment ID: $($createResponse.payment.id)" -ForegroundColor Gray
    
    # Now test getting tenant payments again to see if our payment shows up
    Write-Host ""
    Write-Host "5. Re-testing tenant payments after creation..." -ForegroundColor Cyan
    try {
        $updatedPayments = Invoke-RestMethod -Uri "$BASE_URL/tenants/$TENANT_ID/payments" -Method GET -Headers $headers
        Write-Host "✓ Updated payments retrieved" -ForegroundColor Green
        
        # Look for our test payment
        $testPayment = $updatedPayments.payments | Where-Object { $_.notes -eq "Test payment for duplicate prevention" }
        if ($testPayment) {
            Write-Host "✓ Found our test payment!" -ForegroundColor Green
            Write-Host "  - Payment ID: $($testPayment.id)" -ForegroundColor Gray
            Write-Host "  - Status: $($testPayment.status)" -ForegroundColor Gray
            Write-Host "  - Invoice ID: $($testPayment.invoiceId)" -ForegroundColor Gray
        } else {
            Write-Host "⚠ Test payment not found in tenant payments" -ForegroundColor Yellow
        }
    }
    catch {
        Write-Host "✗ Could not retrieve updated payments: $($_.Exception.Message)" -ForegroundColor Red
    }
}
catch {
    Write-Host "✗ Failed to create manual payment: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host ""
Write-Host "=== Debug Complete ===" -ForegroundColor Green
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Yellow
Write-Host "1. If tenant payments endpoint works, our solution should work" -ForegroundColor White
Write-Host "2. If not, we need to use invoice data with populated payments array" -ForegroundColor White
Write-Host "3. Consider using payment status in invoice directly" -ForegroundColor White

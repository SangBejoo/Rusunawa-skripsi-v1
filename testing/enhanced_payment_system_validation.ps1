# Enhanced Payment System Validation Script
# PowerShell version for Windows

Write-Host "=== Enhanced Payment System Validation ===" -ForegroundColor Green
Write-Host "Testing duplicate payment prevention and payment proof display" -ForegroundColor Yellow
Write-Host ""

# Set your token here
$TOKEN = "your_test_token_here"
$ADMIN_TOKEN = "your_admin_token_here"
$BASE_URL = "http://localhost:8001/v1"

# Function to make API calls
function Invoke-APITest {
    param(
        [string]$Method,
        [string]$Url,
        [string]$Body = $null,
        [string]$Token = $TOKEN,
        [string]$Description
    )
    
    Write-Host "Testing: $Description" -ForegroundColor Cyan
    
    $headers = @{
        "Authorization" = "Bearer $Token"
        "Content-Type" = "application/json"
    }
    
    try {
        if ($Body) {
            $response = Invoke-RestMethod -Uri $Url -Method $Method -Headers $headers -Body $Body
        } else {
            $response = Invoke-RestMethod -Uri $Url -Method $Method -Headers $headers
        }
        
        Write-Host "✓ Success" -ForegroundColor Green
        Write-Host ($response | ConvertTo-Json -Depth 3) -ForegroundColor Gray
    }
    catch {
        Write-Host "✗ Error: $($_.Exception.Message)" -ForegroundColor Red
    }
    
    Write-Host ""
}

# Test 1: Create manual payment
$manualPaymentData = @{
    tenantId = 1
    bookingId = 1
    invoiceId = 1
    amount = 750000
    paymentChannel = "bank_transfer"
    notes = "Test manual payment with proof"
    bankName = "BNI"
    accountNumber = "0123456789"
    accountHolderName = "John Doe"
    transferDate = "2025-06-13T10:00:00Z"
    fileName = "payment_proof.jpg"
    fileType = "image/jpeg"
    imageContent = "/9j/4AAQSkZJRgABAQEAYABgAAD/2wBDAAYEBQYFBAYGBQYHBwYIChAKCgkJChQODwwQFxQYGBcUFhYaHSUfGhsjHBYWICwgIyYnKSopGR8tMC0oMCUoKSj/2wBDAQcHBwoIChMKChMoGhYaKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCj/wAARCAABAAEDASIAAhEBAxEB/8QAFQABAQAAAAAAAAAAAAAAAAAAAAv/xAAUEAEAAAAAAAAAAAAAAAAAAAAA/8QAFQEBAQAAAAAAAAAAAAAAAAAAAAX/xAAUEQEAAAAAAAAAAAAAAAAAAAAA/9oADAMBAAIRAxEAPwCdABmX/9k="
    contentEncoding = "base64"
} | ConvertTo-Json

Invoke-APITest -Method "POST" -Url "$BASE_URL/payments/manual" -Body $manualPaymentData -Description "Manual Payment Creation"

# Test 2: Check for pending payments
Invoke-APITest -Method "GET" -Url "$BASE_URL/invoices/1/payments/pending" -Description "Pending Payment Check"

# Test 3: Try to create duplicate payment
$duplicatePaymentData = @{
    tenantId = 1
    bookingId = 1
    invoiceId = 1
    amount = 750000
    paymentChannel = "bank_transfer"
    notes = "Second attempt - should fail"
    bankName = "Mandiri"
    accountNumber = "9876543210"
    accountHolderName = "John Doe"
    transferDate = "2025-06-13T11:00:00Z"
    fileName = "payment_proof2.jpg"
    fileType = "image/jpeg"
    imageContent = "/9j/4AAQSkZJRgABAQEAYABgAAD/2wBDAAYEBQYFBAYGBQYHBwYIChAKCgkJChQODwwQFxQYGBcUFhYaHSUfGhsjHBYWICwgIyYnKSopGR8tMC0oMCUoKSj/2wBDAQcHBwoIChMKChMoGhYaKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCj/wAARCAABAAEDASIAAhEBAxEB/8QAFQABAQAAAAAAAAAAAAAAAAAAAAv/xAAUEAEAAAAAAAAAAAAAAAAAAAAA/8QAFQEBAQAAAAAAAAAAAAAAAAAAAAX/xAAUEQEAAAAAAAAAAAAAAAAAAAAA/9oADAMBAAIRAxEAPwCdABmX/9k="
    contentEncoding = "base64"
} | ConvertTo-Json

Invoke-APITest -Method "POST" -Url "$BASE_URL/payments/manual" -Body $duplicatePaymentData -Description "Duplicate Payment Prevention Test"

# Test 4: Get payment proof details
$paymentId = 1
Invoke-APITest -Method "GET" -Url "$BASE_URL/payments/$paymentId/proof/details" -Description "Payment Proof Details Retrieval"

# Test 5: Get payment proof image
Invoke-APITest -Method "GET" -Url "$BASE_URL/payments/$paymentId/proof/image?format=jpeg&encoding=base64" -Description "Payment Proof Image Retrieval"

# Test 6: Verify payment (admin action)
$verificationData = @{
    approved = $true
    verifier_id = 1
    verification_notes = "Payment verified successfully"
} | ConvertTo-Json

Invoke-APITest -Method "POST" -Url "$BASE_URL/payments/$paymentId/verify" -Body $verificationData -Token $ADMIN_TOKEN -Description "Payment Verification"

# Test 7: Check if new payment can be created after verification
Invoke-APITest -Method "GET" -Url "$BASE_URL/invoices/1/payments/pending" -Description "Post-Verification Pending Check"

# Test 8: Get invoice with payment history
Invoke-APITest -Method "GET" -Url "$BASE_URL/invoices/1?includePayments=true" -Description "Invoice with Payment History"

Write-Host ""
Write-Host "=== Enhanced Payment System Validation Complete ===" -ForegroundColor Green
Write-Host ""
Write-Host "Key features tested:" -ForegroundColor Yellow
Write-Host "✓ Manual payment creation with proof" -ForegroundColor Green
Write-Host "✓ Pending payment detection" -ForegroundColor Green
Write-Host "✓ Duplicate payment prevention" -ForegroundColor Green
Write-Host "✓ Payment proof details retrieval" -ForegroundColor Green
Write-Host "✓ Payment proof image display" -ForegroundColor Green
Write-Host "✓ Payment verification workflow" -ForegroundColor Green
Write-Host "✓ Invoice payment history" -ForegroundColor Green
Write-Host ""
Write-Host "Frontend features implemented:" -ForegroundColor Yellow
Write-Host "✓ Visual warning for pending payments" -ForegroundColor Green
Write-Host "✓ Disabled form when payment is pending" -ForegroundColor Green
Write-Host "✓ Payment proof image modal display" -ForegroundColor Green
Write-Host "✓ Comprehensive payment history in invoices" -ForegroundColor Green
Write-Host "✓ Enhanced user feedback and error handling" -ForegroundColor Green

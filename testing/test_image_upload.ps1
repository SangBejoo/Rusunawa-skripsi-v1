# Test Manual Payment with Image Upload

Write-Host "Testing Manual Payment with Payment Proof Image Upload" -ForegroundColor Cyan
Write-Host "=======================================================" -ForegroundColor Cyan

# Test data with existing booking and tenant
$tenantId = 1
$bookingId = 1
$invoiceId = 1  # Using existing invoice
$randomSuffix = Get-Random -Minimum 1000 -Maximum 9999
$dueDate = (Get-Date).AddDays(7).ToString("yyyy-MM-ddTHH:mm:ssZ")

# Headers for API requests
$headers = @{
    "Content-Type" = "application/json"
    "Accept" = "application/json"
}

# Create a simple base64 test image (1x1 PNG)
$testImageBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="

Write-Host "`nTest: Manual Payment Creation with Payment Proof" -ForegroundColor Yellow

$manualPaymentRequest = @{
    booking_id = $bookingId
    tenant_id = $tenantId
    invoice_id = $invoiceId
    amount = 500000 + $randomSuffix  # Make amount unique
    payment_channel = "bank_transfer"
    notes = "Test manual payment with receipt upload - Run $randomSuffix"
    bank_name = "BCA"
    account_number = "1234567890"
    account_holder_name = "Test User $randomSuffix"
    transfer_date = (Get-Date).ToString("yyyy-MM-ddTHH:mm:ssZ")
    file_name = "test_receipt_$randomSuffix.png"
    file_type = "image/png"
    content = $testImageBase64
} | ConvertTo-Json -Depth 3

Write-Host "Sending manual payment request to /v1/payments/manual..." -ForegroundColor White

try 
{
    $manualPaymentResponse = Invoke-RestMethod -Uri "http://localhost:8001/v1/payments/manual" -Method POST -Headers $headers -Body $manualPaymentRequest -TimeoutSec 30
    
    Write-Host "Manual Payment Response:" -ForegroundColor Green
    $manualPaymentResponse | ConvertTo-Json -Depth 5 | Write-Host
    
    if ($manualPaymentResponse.status.status -eq "success") 
    {
        Write-Host "✅ SUCCESS: Manual payment created successfully" -ForegroundColor Green
        $paymentId = $manualPaymentResponse.payment.payment_id
        Write-Host "Payment ID: $paymentId" -ForegroundColor White
        
        # Check if proof was uploaded
        if ($manualPaymentResponse.proof) 
        {
            Write-Host "✅ SUCCESS: Payment proof was uploaded and linked" -ForegroundColor Green
            Write-Host "Proof file: $($manualPaymentResponse.proof.file_name)" -ForegroundColor White
        }
        else 
        {
            Write-Host "⚠️  WARNING: Payment proof information not in response" -ForegroundColor Yellow
        }
    } 
    else 
    {
        Write-Host "❌ FAILED: Manual payment creation failed" -ForegroundColor Red
        Write-Host "Error: $($manualPaymentResponse.status.message)" -ForegroundColor Red
    }
} 
catch 
{
    Write-Host "❌ Error in manual payment test:" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
}

Write-Host "`nCheck storage directory for uploaded files:" -ForegroundColor Cyan
try 
{
    $storageItems = Get-ChildItem -Path "storage\payment_proofs" -Recurse -ErrorAction SilentlyContinue
    if ($storageItems) 
    {
        Write-Host "Files found in storage/payment_proofs:" -ForegroundColor Green
        $storageItems | ForEach-Object { Write-Host "  $($_.FullName)" -ForegroundColor White }
    }
    else 
    {
        Write-Host "No files found in storage/payment_proofs (may be empty or not exist yet)" -ForegroundColor Yellow
    }
}
catch 
{
    Write-Host "Could not access storage directory: $($_.Exception.Message)" -ForegroundColor Yellow
}

Write-Host "`nTest completed!" -ForegroundColor Cyan

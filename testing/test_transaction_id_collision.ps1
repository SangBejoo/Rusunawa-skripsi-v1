# Test script to demonstrate and fix transaction ID collision issue
Write-Host "Testing Transaction ID Collision Issue" -ForegroundColor Yellow
Write-Host "====================================" -ForegroundColor Yellow

# Test current transaction ID generation algorithm
$timestamp = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
$bookingId = 123
$invoiceId = 456

Write-Host "`nCurrent Algorithm Results:" -ForegroundColor Cyan
Write-Host "Timestamp: $timestamp"

# Generate multiple IDs with same parameters (simulating rapid requests)
$ids = @()
for ($i = 0; $i -lt 5; $i++) {
    $currentTimestamp = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
    $transactionId = "ORDER-$invoiceId-$bookingId-$currentTimestamp"
    $ids += $transactionId
    Write-Host "ID $($i+1): $transactionId"
    Start-Sleep -Milliseconds 100  # Small delay
}

# Check for duplicates
$duplicates = $ids | Group-Object | Where-Object {$_.Count -gt 1}
if ($duplicates) {
    Write-Host "`n❌ PROBLEM DETECTED: Duplicate transaction IDs found!" -ForegroundColor Red
    $duplicates | ForEach-Object {
        Write-Host "  Duplicate: $($_.Name) (occurred $($_.Count) times)" -ForegroundColor Red
    }
} else {
    Write-Host "`n✅ No duplicates found in this test run" -ForegroundColor Green
}

Write-Host "`n" -ForegroundColor Yellow
Write-Host "Testing Improved Algorithm:" -ForegroundColor Yellow
Write-Host "============================" -ForegroundColor Yellow

# Test improved algorithm with UUID component
Write-Host "`nImproved Algorithm Results:" -ForegroundColor Cyan
$improvedIds = @()
for ($i = 0; $i -lt 5; $i++) {
    $currentTimestamp = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
    $randomComponent = [System.Guid]::NewGuid().ToString("N").Substring(0, 8)
    $transactionId = "ORDER-$invoiceId-$bookingId-$currentTimestamp-$randomComponent"
    $improvedIds += $transactionId
    Write-Host "ID $($i+1): $transactionId"
    Start-Sleep -Milliseconds 100
}

# Check for duplicates in improved version
$improvedDuplicates = $improvedIds | Group-Object | Where-Object {$_.Count -gt 1}
if ($improvedDuplicates) {
    Write-Host "`n❌ Unexpected: Duplicates found even with improved algorithm!" -ForegroundColor Red
} else {
    Write-Host "`n✅ SUCCESS: No duplicates with improved algorithm" -ForegroundColor Green
}

Write-Host "`n" -ForegroundColor Yellow
Write-Host "Testing Database Transaction ID Constraint:" -ForegroundColor Yellow
Write-Host "===========================================" -ForegroundColor Yellow

# Test with actual API calls
$testData = @{
    "booking_id" = 1
    "tenant_id" = 1
    "invoice_id" = 1
    "amount" = 100000
    "enable_midtrans" = $false
} | ConvertTo-Json

Write-Host "`nTesting manual payment creation (should work)..." -ForegroundColor Cyan

try {
    $response1 = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" -Method POST -Body $testData -ContentType "application/json"
    Write-Host "✅ First manual payment created successfully" -ForegroundColor Green
    Write-Host "Invoice ID: $($response1.invoice_id), Payment Method: $($response1.payment_method)" -ForegroundColor Gray
} catch {
    Write-Host "❌ Failed to create first manual payment: $($_.Exception.Message)" -ForegroundColor Red
}

# Wait a moment and try again to test for collision
Start-Sleep -Seconds 1

try {
    $response2 = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" -Method POST -Body $testData -ContentType "application/json"
    Write-Host "✅ Second manual payment created successfully" -ForegroundColor Green
    Write-Host "Invoice ID: $($response2.invoice_id), Payment Method: $($response2.payment_method)" -ForegroundColor Gray
} catch {
    if ($_.Exception.Message -like "*duplicate*" -or $_.Exception.Message -like "*constraint*") {
        Write-Host "❌ CONFIRMED: Transaction ID collision detected in database!" -ForegroundColor Red
        Write-Host "Error: $($_.Exception.Message)" -ForegroundColor Red
    } else {
        Write-Host "❌ Unexpected error: $($_.Exception.Message)" -ForegroundColor Yellow
    }
}

Write-Host "`n" -ForegroundColor Yellow
Write-Host "====================" -ForegroundColor Yellow
Write-Host "TEST COMPLETE" -ForegroundColor Yellow
Write-Host "====================" -ForegroundColor Yellow

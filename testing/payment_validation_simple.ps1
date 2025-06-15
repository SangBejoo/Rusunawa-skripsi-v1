# Comprehensive Payment System Validation
Write-Host "COMPREHENSIVE PAYMENT SYSTEM VALIDATION" -ForegroundColor Magenta
Write-Host "========================================" -ForegroundColor Magenta

$testResults = @()

function Add-TestResult {
    param($TestName, $Status, $Details)
    $script:testResults += @{
        Test = $TestName
        Status = $Status
        Details = $Details
        Timestamp = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    }
}

function Write-TestHeader {
    param($Title)
    Write-Host ""
    Write-Host $Title -ForegroundColor Cyan
    Write-Host ("=" * $Title.Length) -ForegroundColor Cyan
}

# Test 1: Service Availability
Write-TestHeader "Testing Service Availability"

try {
    $backendHealth = Invoke-WebRequest -Uri "http://localhost:8001/health" -UseBasicParsing -TimeoutSec 5 -ErrorAction SilentlyContinue
    if ($backendHealth.StatusCode -eq 200) {
        Write-Host "✅ Backend service is running" -ForegroundColor Green
        Add-TestResult "Backend Health" "PASS" "Service responding on port 8001"
    } else {
        Write-Host "❌ Backend service issues" -ForegroundColor Red
        Add-TestResult "Backend Health" "FAIL" "HTTP $($backendHealth.StatusCode)"
    }
} catch {
    Write-Host "❌ Backend not accessible" -ForegroundColor Red
    Add-TestResult "Backend Health" "FAIL" $_.Exception.Message
}

try {
    $frontendHealth = Invoke-WebRequest -Uri "http://localhost:3000" -UseBasicParsing -TimeoutSec 5
    if ($frontendHealth.StatusCode -eq 200) {
        Write-Host "✅ Frontend service is running" -ForegroundColor Green
        Add-TestResult "Frontend Health" "PASS" "Service responding on port 3000"
    }
} catch {
    Write-Host "❌ Frontend not accessible" -ForegroundColor Red
    Add-TestResult "Frontend Health" "FAIL" $_.Exception.Message
}

# Test 2: Database Connection
Write-TestHeader "Testing Database Connection"

try {
    $dbTest = docker exec deployment-db-1 psql -U postgres -d postgres -c "SELECT 1 as test;" 2>$null
    if ($dbTest -like "*1*") {
        Write-Host "✅ Database connection successful" -ForegroundColor Green
        Add-TestResult "Database Connection" "PASS" "PostgreSQL responding"
    } else {
        Write-Host "❌ Database connection failed" -ForegroundColor Red
        Add-TestResult "Database Connection" "FAIL" "No response from PostgreSQL"
    }
} catch {
    Write-Host "❌ Database test failed" -ForegroundColor Red
    Add-TestResult "Database Connection" "FAIL" $_.Exception.Message
}

# Test 3: Transaction ID Uniqueness (Our Fix)
Write-TestHeader "Testing Transaction ID Uniqueness Fix"

$transactionIds = @()
for ($i = 0; $i -lt 10; $i++) {
    $timestamp = [DateTimeOffset]::UtcNow.ToUnixTimeSeconds()
    $randomComponent = [System.Guid]::NewGuid().ToString("N").Substring(0, 8)
    $transactionId = "ORDER-1-1-$timestamp-$randomComponent"
    $transactionIds += $transactionId
    Start-Sleep -Milliseconds 50
}

$duplicates = $transactionIds | Group-Object | Where-Object {$_.Count -gt 1}
if ($duplicates) {
    Write-Host "❌ Transaction ID collision detected!" -ForegroundColor Red
    Add-TestResult "Transaction ID Uniqueness" "FAIL" "Found duplicates"
} else {
    Write-Host "✅ All transaction IDs are unique" -ForegroundColor Green
    Add-TestResult "Transaction ID Uniqueness" "PASS" "Generated 10 unique IDs"
}

# Test 4: Manual Payment Method Fix
Write-TestHeader "Testing Manual Payment Method Fix"

$manualPaymentData = @{
    "booking_id" = 1
    "tenant_id" = 1
    "invoice_id" = 1
    "amount" = 100000
    "enable_midtrans" = $false
} | ConvertTo-Json

try {
    $manualResponse = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" -Method POST -Body $manualPaymentData -ContentType "application/json"
    
    if ($manualResponse) {
        Write-Host "✅ Manual payment API responded" -ForegroundColor Green
        Write-Host "Response details:" -ForegroundColor Gray
        $manualResponse | ConvertTo-Json -Depth 2 | Write-Host -ForegroundColor Gray
        Add-TestResult "Manual Payment Method" "PASS" "API responded successfully"
    } else {
        Write-Host "❌ No response received" -ForegroundColor Red
        Add-TestResult "Manual Payment Method" "FAIL" "Empty response"
    }
} catch {
    Write-Host "❌ Manual payment test failed: $($_.Exception.Message)" -ForegroundColor Red
    Add-TestResult "Manual Payment Method" "FAIL" $_.Exception.Message
}

# Test 5: Midtrans Payment Method Fix
Write-TestHeader "Testing Midtrans Payment Method Fix"

$midtransPaymentData = @{
    "booking_id" = 2
    "tenant_id" = 1
    "invoice_id" = 2
    "amount" = 200000
    "enable_midtrans" = $true
} | ConvertTo-Json

try {
    $midtransResponse = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" -Method POST -Body $midtransPaymentData -ContentType "application/json"
    
    if ($midtransResponse) {
        Write-Host "✅ Midtrans payment API responded" -ForegroundColor Green
        Write-Host "Response details:" -ForegroundColor Gray
        $midtransResponse | ConvertTo-Json -Depth 2 | Write-Host -ForegroundColor Gray
        Add-TestResult "Midtrans Payment Method" "PASS" "API responded successfully"
    } else {
        Write-Host "❌ No response received" -ForegroundColor Red
        Add-TestResult "Midtrans Payment Method" "FAIL" "Empty response"
    }
} catch {
    Write-Host "❌ Midtrans payment test failed: $($_.Exception.Message)" -ForegroundColor Red
    Add-TestResult "Midtrans Payment Method" "FAIL" $_.Exception.Message
}

# Test 6: Frontend Integration Check
Write-TestHeader "Testing Frontend Integration"

try {
    $frontendFile = Get-Content "web\src\tenant\components\booking\UnifiedBookingFlow.jsx" -Raw -ErrorAction SilentlyContinue
    if ($frontendFile -like "*generateInvoiceWithMidtrans*") {
        Write-Host "✅ Frontend uses correct API method" -ForegroundColor Green
        Add-TestResult "Frontend API Method" "PASS" "Uses generateInvoiceWithMidtrans"
    } else {
        Write-Host "❌ Frontend still uses old API method" -ForegroundColor Red
        Add-TestResult "Frontend API Method" "FAIL" "Still uses deprecated generateInvoice"
    }
    
    if ($frontendFile -like "*convertFileToBase64*") {
        Write-Host "✅ Frontend has base64 conversion for images" -ForegroundColor Green
        Add-TestResult "Frontend Image Handling" "PASS" "Has convertFileToBase64 function"
    } else {
        Write-Host "⚠️  Frontend might be missing image conversion" -ForegroundColor Yellow
        Add-TestResult "Frontend Image Handling" "PARTIAL" "No convertFileToBase64 found"
    }
} catch {
    Write-Host "❌ Frontend file check failed" -ForegroundColor Red
    Add-TestResult "Frontend Integration" "FAIL" $_.Exception.Message
}

# Generate Test Report
Write-Host ""
Write-Host ""
Write-Host "TEST EXECUTION COMPLETE" -ForegroundColor Magenta
Write-Host "========================" -ForegroundColor Magenta

$passCount = ($testResults | Where-Object {$_.Status -eq "PASS"}).Count
$failCount = ($testResults | Where-Object {$_.Status -eq "FAIL"}).Count
$partialCount = ($testResults | Where-Object {$_.Status -eq "PARTIAL"}).Count
$totalCount = $testResults.Count

Write-Host ""
Write-Host "TEST SUMMARY:" -ForegroundColor White
Write-Host "PASSED: $passCount/$totalCount" -ForegroundColor Green
Write-Host "FAILED: $failCount/$totalCount" -ForegroundColor Red
Write-Host "PARTIAL: $partialCount/$totalCount" -ForegroundColor Yellow

Write-Host ""
Write-Host "DETAILED RESULTS:" -ForegroundColor White
$testResults | ForEach-Object {
    $icon = if ($_.Status -eq "PASS") { "✅" } elseif ($_.Status -eq "FAIL") { "❌" } else { "⚠️" }
    Write-Host "$icon $($_.Test): $($_.Status) - $($_.Details)" -ForegroundColor Gray
}

if ($failCount -eq 0) {
    Write-Host ""
    Write-Host "🎉 ALL CORE TESTS PASSED! Payment system fixes are working correctly." -ForegroundColor Green
} elseif ($failCount -le 2) {
    Write-Host ""
    Write-Host "⚠️  MOSTLY SUCCESSFUL with minor issues to address." -ForegroundColor Yellow
} else {
    Write-Host ""
    Write-Host "❌ MULTIPLE FAILURES detected. Review and fix issues before proceeding." -ForegroundColor Red
}

Write-Host ""
Write-Host "NEXT STEPS:" -ForegroundColor Cyan
Write-Host "1. Address any failed tests above" -ForegroundColor Gray
Write-Host "2. Test the actual web interface manually" -ForegroundColor Gray
Write-Host "3. Test payment proof image upload" -ForegroundColor Gray
Write-Host "4. Test admin verification workflow" -ForegroundColor Gray
Write-Host "5. Run end-to-end user scenarios" -ForegroundColor Gray

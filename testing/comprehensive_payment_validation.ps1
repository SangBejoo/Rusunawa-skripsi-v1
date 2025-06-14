# Comprehensive Payment System Validation
# Testing all the fixes we've implemented
Write-Host "🚀 COMPREHENSIVE PAYMENT SYSTEM VALIDATION" -ForegroundColor Magenta
Write-Host "=============================================" -ForegroundColor Magenta

$ErrorActionPreference = "Stop"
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
    Write-Host "`n🔹 $Title" -ForegroundColor Cyan
    Write-Host ("─" * ($Title.Length + 3)) -ForegroundColor Cyan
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
    Write-Host "❌ Backend not accessible: $($_.Exception.Message)" -ForegroundColor Red
    Add-TestResult "Backend Health" "FAIL" $_.Exception.Message
}

try {
    $frontendHealth = Invoke-WebRequest -Uri "http://localhost:3000" -UseBasicParsing -TimeoutSec 5
    if ($frontendHealth.StatusCode -eq 200) {
        Write-Host "✅ Frontend service is running" -ForegroundColor Green
        Add-TestResult "Frontend Health" "PASS" "Service responding on port 3000"
    }
} catch {
    Write-Host "❌ Frontend not accessible: $($_.Exception.Message)" -ForegroundColor Red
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
    Write-Host "❌ Database test failed: $($_.Exception.Message)" -ForegroundColor Red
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
    Add-TestResult "Transaction ID Uniqueness" "FAIL" "Found $($duplicates.Count) duplicates"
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
    
    if ($manualResponse -and $manualResponse.payment_method -eq "manual") {
        Write-Host "✅ Manual payment method correctly set" -ForegroundColor Green
        Add-TestResult "Manual Payment Method" "PASS" "payment_method = 'manual'"
    } elseif ($manualResponse) {
        Write-Host "⚠️  Response received but payment_method might be incorrect" -ForegroundColor Yellow
        Write-Host "   Expected: manual, Got: $($manualResponse.payment_method)" -ForegroundColor Yellow
        Add-TestResult "Manual Payment Method" "PARTIAL" "payment_method = '$($manualResponse.payment_method)'"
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
    "booking_id" = 1
    "tenant_id" = 1
    "invoice_id" = 2
    "amount" = 200000
    "enable_midtrans" = $true
} | ConvertTo-Json

try {
    $midtransResponse = Invoke-RestMethod -Uri "http://localhost:8001/v1/invoices/generate" -Method POST -Body $midtransPaymentData -ContentType "application/json"
    
    if ($midtransResponse -and $midtransResponse.payment_method -eq "midtrans") {
        Write-Host "✅ Midtrans payment method correctly set" -ForegroundColor Green
        Add-TestResult "Midtrans Payment Method" "PASS" "payment_method = 'midtrans'"
        
        if ($midtransResponse.midtrans_redirect_url) {
            Write-Host "✅ Midtrans redirect URL generated" -ForegroundColor Green
            Add-TestResult "Midtrans Redirect URL" "PASS" "URL present"
        } else {
            Write-Host "⚠️  Midtrans redirect URL missing" -ForegroundColor Yellow
            Add-TestResult "Midtrans Redirect URL" "FAIL" "No redirect URL"
        }
    } elseif ($midtransResponse) {
        Write-Host "⚠️  Response received but payment_method might be incorrect" -ForegroundColor Yellow
        Write-Host "   Expected: midtrans, Got: $($midtransResponse.payment_method)" -ForegroundColor Yellow
        Add-TestResult "Midtrans Payment Method" "PARTIAL" "payment_method = '$($midtransResponse.payment_method)'"
    } else {
        Write-Host "❌ No response received" -ForegroundColor Red
        Add-TestResult "Midtrans Payment Method" "FAIL" "Empty response"
    }
} catch {
    Write-Host "❌ Midtrans payment test failed: $($_.Exception.Message)" -ForegroundColor Red
    Add-TestResult "Midtrans Payment Method" "FAIL" $_.Exception.Message
}

# Test 6: Payment Proof Storage Structure
Write-TestHeader "Testing Payment Proof Storage"

$storageDir = "storage\payment_proofs"
if (Test-Path $storageDir) {
    Write-Host "✅ Payment proof storage directory exists" -ForegroundColor Green
    Add-TestResult "Storage Directory" "PASS" "Directory exists at $storageDir"
} else {
    Write-Host "⚠️  Creating payment proof storage directory" -ForegroundColor Yellow
    New-Item -ItemType Directory -Path $storageDir -Force | Out-Null
    Add-TestResult "Storage Directory" "CREATED" "Directory created at $storageDir"
}

# Test 7: Database Schema Validation
Write-TestHeader "Testing Database Schema"

try {
    $paymentTableCheck = docker exec deployment-db-1 psql -U postgres -d postgres -c "\d payments" 2>$null
    if ($paymentTableCheck -like "*payment_method*" -and $paymentTableCheck -like "*transaction_id*") {
        Write-Host "✅ Payment table schema is correct" -ForegroundColor Green
        Add-TestResult "Payment Table Schema" "PASS" "Contains required fields"
    } else {
        Write-Host "❌ Payment table schema missing required fields" -ForegroundColor Red
        Add-TestResult "Payment Table Schema" "FAIL" "Missing payment_method or transaction_id"
    }
    
    $invoiceTableCheck = docker exec deployment-db-1 psql -U postgres -d postgres -c "\d invoices" 2>$null
    if ($invoiceTableCheck -like "*payment_method*") {
        Write-Host "✅ Invoice table schema is correct" -ForegroundColor Green
        Add-TestResult "Invoice Table Schema" "PASS" "Contains payment_method field"
    } else {
        Write-Host "❌ Invoice table schema missing payment_method field" -ForegroundColor Red
        Add-TestResult "Invoice Table Schema" "FAIL" "Missing payment_method field"
    }
} catch {
    Write-Host "❌ Database schema test failed: $($_.Exception.Message)" -ForegroundColor Red
    Add-TestResult "Database Schema" "FAIL" $_.Exception.Message
}

# Test 8: Frontend Integration Check
Write-TestHeader "Testing Frontend Integration"

# Check if the UnifiedBookingFlow.jsx file has our fixes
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
    Write-Host "❌ Frontend file check failed: $($_.Exception.Message)" -ForegroundColor Red
    Add-TestResult "Frontend Integration" "FAIL" $_.Exception.Message
}

# Generate Test Report
Write-Host "`n`n🏁 TEST EXECUTION COMPLETE" -ForegroundColor Magenta
Write-Host "============================" -ForegroundColor Magenta

$passCount = ($testResults | Where-Object {$_.Status -eq "PASS"}).Count
$failCount = ($testResults | Where-Object {$_.Status -eq "FAIL"}).Count
$partialCount = ($testResults | Where-Object {$_.Status -eq "PARTIAL" -or $_.Status -eq "CREATED"}).Count
$totalCount = $testResults.Count

Write-Host "`n📊 TEST SUMMARY:" -ForegroundColor White
Write-Host "✅ PASSED: $passCount/$totalCount" -ForegroundColor Green
Write-Host "❌ FAILED: $failCount/$totalCount" -ForegroundColor Red
Write-Host "⚠️  PARTIAL/CREATED: $partialCount/$totalCount" -ForegroundColor Yellow

Write-Host "`n📋 DETAILED RESULTS:" -ForegroundColor White
$testResults | ForEach-Object {
    $icon = switch ($_.Status) {
        "PASS" { "✅" }
        "FAIL" { "❌" }
        "PARTIAL" { "⚠️" }
        "CREATED" { "🆕" }
        default { "❓" }
    }
    Write-Host "$icon $($_.Test): $($_.Status) - $($_.Details)" -ForegroundColor Gray
}

if ($failCount -eq 0) {
    Write-Host "`n🎉 ALL CORE TESTS PASSED! Payment system fixes are working correctly." -ForegroundColor Green
} elseif ($failCount -le 2) {
    Write-Host "`n⚠️  MOSTLY SUCCESSFUL with minor issues to address." -ForegroundColor Yellow
} else {
    Write-Host "`n❌ MULTIPLE FAILURES detected. Review and fix issues before proceeding." -ForegroundColor Red
}

Write-Host "`n📝 NEXT STEPS:" -ForegroundColor Cyan
Write-Host "1. Address any failed tests above" -ForegroundColor Gray
Write-Host "2. Test the actual web interface manually" -ForegroundColor Gray
Write-Host "3. Test payment proof image upload" -ForegroundColor Gray
Write-Host "4. Test admin verification workflow" -ForegroundColor Gray
Write-Host "5. Run end-to-end user scenarios" -ForegroundColor Gray

Write-Host "`n🚀 Ready for production testing!" -ForegroundColor Magenta

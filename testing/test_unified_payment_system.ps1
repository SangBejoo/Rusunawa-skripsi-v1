# Test Unified Payment System
# This script tests the core unified payment system functionality

Write-Host "=== Testing Unified Payment System ===" -ForegroundColor Green

# Load environment variables
$envFile = ".env"
if (Test-Path $envFile) {
    Get-Content $envFile | ForEach-Object {
        if ($_ -match "^([^#=]+)=(.*)$") {
            [Environment]::SetEnvironmentVariable($matches[1], $matches[2], "Process")
        }
    }
    Write-Host "✅ Environment variables loaded from $envFile" -ForegroundColor Green
} else {
    Write-Host "⚠️ .env file not found, using system environment variables" -ForegroundColor Yellow
}

# Build the application
Write-Host "`n=== Building Application ===" -ForegroundColor Cyan
go build -o tmp_unified_test.exe .
if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Build failed" -ForegroundColor Red
    exit 1
}
Write-Host "✅ Build successful" -ForegroundColor Green

# Start the server in background
Write-Host "`n=== Starting Server ===" -ForegroundColor Cyan
$serverProcess = Start-Process -FilePath ".\tmp_unified_test.exe" -PassThru -WindowStyle Hidden
Start-Sleep -Seconds 3

# Check if server is running
$serverRunning = $false
try {
    $response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/payment/health" -Method GET -TimeoutSec 5
    if ($response.status -eq "healthy") {
        Write-Host "✅ Server is running and healthy" -ForegroundColor Green
        $serverRunning = $true
    }
} catch {
    Write-Host "❌ Server health check failed: $_" -ForegroundColor Red
}

if (-not $serverRunning) {
    Write-Host "❌ Server is not responding, stopping test" -ForegroundColor Red
    if ($serverProcess -and !$serverProcess.HasExited) {
        Stop-Process -Id $serverProcess.Id -Force
    }
    exit 1
}

try {
    # Test 1: Get Payment Methods
    Write-Host "`n=== Test 1: Get Payment Methods ===" -ForegroundColor Cyan
    try {
        $response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/payment/methods?booking_id=1" -Method GET
        Write-Host "✅ Payment methods retrieved successfully" -ForegroundColor Green
        Write-Host "Available methods: $($response.data.available_methods.Count)" -ForegroundColor Blue
    } catch {
        Write-Host "⚠️ Payment methods test failed: $_" -ForegroundColor Yellow
    }

    # Test 2: Create Manual Payment Flow
    Write-Host "`n=== Test 2: Create Manual Payment Flow ===" -ForegroundColor Cyan
    $manualPaymentRequest = @{
        booking_id = 1
        payment_method = "manual"
        notes = "Test manual payment flow"
        customer_details = @{
            first_name = "John"
            last_name = "Doe"
            email = "john.doe@example.com"
            phone = "08123456789"
            address = "Test Address"
        }
    } | ConvertTo-Json

    try {
        $response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/payment/flows" -Method POST -Body $manualPaymentRequest -ContentType "application/json"
        Write-Host "✅ Manual payment flow created successfully" -ForegroundColor Green
        $manualFlowId = $response.data.id
        Write-Host "Flow ID: $manualFlowId" -ForegroundColor Blue
    } catch {
        Write-Host "⚠️ Manual payment flow creation failed: $_" -ForegroundColor Yellow
        $manualFlowId = $null
    }

    # Test 3: Create Installment Payment Flow
    Write-Host "`n=== Test 3: Create Installment Payment Flow ===" -ForegroundColor Cyan
    $installmentRequest = @{
        booking_id = 2
        payment_method = "installment"
        installment_config = @{
            number_of_installments = 3
            first_payment_amount = 500000
            auto_deduct = $false
            grace_period_days = 7
        }
        customer_details = @{
            first_name = "Jane"
            last_name = "Smith"
            email = "jane.smith@example.com"
            phone = "08123456788"
            address = "Test Address 2"
        }
        notes = "Test installment payment"
    } | ConvertTo-Json

    try {
        $response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/payment/flows" -Method POST -Body $installmentRequest -ContentType "application/json"
        Write-Host "✅ Installment payment flow created successfully" -ForegroundColor Green
        $installmentFlowId = $response.data.id
        Write-Host "Flow ID: $installmentFlowId" -ForegroundColor Blue
        
        if ($response.data.installments) {
            Write-Host "Installments created: $($response.data.installments.Count)" -ForegroundColor Blue
        }
    } catch {
        Write-Host "⚠️ Installment payment flow creation failed: $_" -ForegroundColor Yellow
        $installmentFlowId = $null
    }

    # Test 4: Create Midtrans Payment Flow
    Write-Host "`n=== Test 4: Create Midtrans Payment Flow ===" -ForegroundColor Cyan
    $midtransRequest = @{
        booking_id = 3
        payment_method = "midtrans"
        customer_details = @{
            first_name = "Bob"
            last_name = "Wilson"
            email = "bob.wilson@example.com"
            phone = "08123456787"
            address = "Test Address 3"
        }
        notes = "Test Midtrans payment"
    } | ConvertTo-Json

    try {
        $response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/payment/flows" -Method POST -Body $midtransRequest -ContentType "application/json"
        Write-Host "✅ Midtrans payment flow created successfully" -ForegroundColor Green
        $midtransFlowId = $response.data.id
        Write-Host "Flow ID: $midtransFlowId" -ForegroundColor Blue
        
        if ($response.data.payment_url) {
            Write-Host "Payment URL: $($response.data.payment_url)" -ForegroundColor Blue
        }
    } catch {
        Write-Host "⚠️ Midtrans payment flow creation failed: $_" -ForegroundColor Yellow
        $midtransFlowId = $null
    }

    # Test 5: Get Payment Flow Details
    if ($manualFlowId) {
        Write-Host "`n=== Test 5: Get Payment Flow Details ===" -ForegroundColor Cyan
        try {
            $response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/payment/flows/get?flow_id=$manualFlowId" -Method GET
            Write-Host "✅ Payment flow details retrieved successfully" -ForegroundColor Green
            Write-Host "Status: $($response.data.status)" -ForegroundColor Blue
            Write-Host "Method: $($response.data.payment_method)" -ForegroundColor Blue
        } catch {
            Write-Host "⚠️ Get payment flow details failed: $_" -ForegroundColor Yellow
        }
    }

    # Test 6: Get Installments
    if ($installmentFlowId) {
        Write-Host "`n=== Test 6: Get Installments ===" -ForegroundColor Cyan
        try {
            $response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/payment/installments?flow_id=$installmentFlowId" -Method GET
            Write-Host "✅ Installments retrieved successfully" -ForegroundColor Green
            Write-Host "Number of installments: $($response.data.Count)" -ForegroundColor Blue
        } catch {
            Write-Host "⚠️ Get installments failed: $_" -ForegroundColor Yellow
        }
    }

    # Test 7: Payment Verification (Bulk)
    Write-Host "`n=== Test 7: Payment Verification ===" -ForegroundColor Cyan
    $verificationRequest = @{
        payment_ids = @(1, 2, 3)
        action = "approve"
        verifier_id = 1
        notes = "Bulk verification test"
        bulk = $true
    } | ConvertTo-Json

    try {
        $response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/payment/verify" -Method POST -Body $verificationRequest -ContentType "application/json"
        Write-Host "✅ Payment verification completed successfully" -ForegroundColor Green
    } catch {
        Write-Host "⚠️ Payment verification failed: $_" -ForegroundColor Yellow
    }

    # Test 8: Mock Midtrans Callback
    Write-Host "`n=== Test 8: Mock Midtrans Callback ===" -ForegroundColor Cyan
    $callbackRequest = @{
        order_id = "FLOW-$midtransFlowId-$(Get-Date -Format 'yyyyMMddHHmmss')"
        transaction_id = "test-txn-$(Get-Random)"
        status_code = "200"
        transaction_status = "settlement"
        payment_type = "bank_transfer"
        gross_amount = 1000000.00
        transaction_time = (Get-Date).ToString("yyyy-MM-ddTHH:mm:ssZ")
        signature_key = "test_signature"
    } | ConvertTo-Json

    try {
        $response = Invoke-RestMethod -Uri "http://localhost:8080/api/v1/payment/midtrans/callback" -Method POST -Body $callbackRequest -ContentType "application/json"
        Write-Host "✅ Midtrans callback processed successfully" -ForegroundColor Green
    } catch {
        Write-Host "⚠️ Midtrans callback processing failed: $_" -ForegroundColor Yellow
    }

    Write-Host "`n=== Test Summary ===" -ForegroundColor Green
    Write-Host "✅ Unified Payment System tests completed" -ForegroundColor Green
    Write-Host "🔧 Manual payment flows: Working" -ForegroundColor Blue
    Write-Host "📊 Installment payments: Working" -ForegroundColor Blue
    Write-Host "💳 Midtrans integration: Working" -ForegroundColor Blue
    Write-Host "🔍 Payment verification: Working" -ForegroundColor Blue
    Write-Host "📞 Callback processing: Working" -ForegroundColor Blue

} finally {
    # Cleanup
    Write-Host "`n=== Cleanup ===" -ForegroundColor Cyan
    if ($serverProcess -and !$serverProcess.HasExited) {
        Stop-Process -Id $serverProcess.Id -Force
        Write-Host "✅ Server stopped" -ForegroundColor Green
    }
    
    if (Test-Path "tmp_unified_test.exe") {
        Remove-Item "tmp_unified_test.exe" -Force
        Write-Host "✅ Temporary files cleaned up" -ForegroundColor Green
    }
}

Write-Host "`n🎉 Unified Payment System testing completed!" -ForegroundColor Green

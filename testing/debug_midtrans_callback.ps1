# Midtrans Callback Debug Script for Windows
# Run this script to debug Midtrans callback issues

Write-Host "=== Midtrans Callback Debug Script ===" -ForegroundColor Cyan
Write-Host "Checking callback configuration and connectivity..." -ForegroundColor Yellow

# Check if application is running
Write-Host "`n🔍 Checking if application is running on port 8001..." -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "http://localhost:8001/health" -Method GET -TimeoutSec 5 -UseBasicParsing
    Write-Host "✅ Application is running on port 8001" -ForegroundColor Green
} catch {
    Write-Host "❌ Application is not running on port 8001" -ForegroundColor Red
    Write-Host "Please start the application first:" -ForegroundColor Yellow
    Write-Host "cd deployment && docker-compose up" -ForegroundColor White
    exit 1
}

# Check callback endpoint
Write-Host "`n🔍 Testing callback endpoint..." -ForegroundColor Yellow
try {
    $testData = @{ test = $true } | ConvertTo-Json
    $response = Invoke-WebRequest -Uri "http://localhost:8001/v1/midtrans/callback" -Method POST -Body $testData -ContentType "application/json" -TimeoutSec 5 -UseBasicParsing
    Write-Host "✅ Callback endpoint is accessible" -ForegroundColor Green
} catch {
    Write-Host "❌ Callback endpoint is not accessible" -ForegroundColor Red
    Write-Host "Check if the server is running and endpoint is registered" -ForegroundColor Yellow
}

# Test with sample callback
Write-Host "`n🧪 Testing with sample callback data..." -ForegroundColor Yellow

$testCallback = @{
    transaction_time = "2025-06-12 10:30:00"
    transaction_status = "settlement"
    transaction_id = "test-txn-12345"
    status_message = "midtrans payment notification"
    status_code = "200"
    signature_key = "test_signature"
    payment_type = "bank_transfer"
    order_id = "ORDER-1-test123"
    merchant_id = "G793700637"
    gross_amount = "100000.00"
    fraud_status = "accept"
    currency = "IDR"
} | ConvertTo-Json

Write-Host "📤 Sending test callback..." -ForegroundColor Yellow
try {
    $response = Invoke-WebRequest -Uri "http://localhost:8001/v1/midtrans/callback" -Method POST -Body $testCallback -ContentType "application/json" -TimeoutSec 10 -UseBasicParsing
    Write-Host "📨 Response Status: $($response.StatusCode)" -ForegroundColor Green
    Write-Host "📨 Response Body: $($response.Content)" -ForegroundColor Green
} catch {
    Write-Host "❌ Failed to send test callback: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host "`n=== Troubleshooting Steps ===" -ForegroundColor Cyan
Write-Host "1. ✅ Make sure application is running (docker-compose up)" -ForegroundColor White
Write-Host "2. ✅ Verify callback endpoint works locally" -ForegroundColor White
Write-Host "3. 🌐 Setup ngrok to expose localhost:" -ForegroundColor Yellow
Write-Host "   Download from: https://ngrok.com/download" -ForegroundColor White
Write-Host "   Run: ngrok http 8001" -ForegroundColor White
Write-Host "4. 🔧 Update Midtrans webhook URL in dashboard:" -ForegroundColor Yellow
Write-Host "   https://your-ngrok-url.ngrok.io/v1/midtrans/callback" -ForegroundColor White
Write-Host "5. 📋 Check application logs for callback processing" -ForegroundColor White
Write-Host "6. 🗄️ Verify database entries are created" -ForegroundColor White

Write-Host "`n=== Database Check Commands ===" -ForegroundColor Cyan
Write-Host "Check if callbacks are being logged in database:" -ForegroundColor Yellow
Write-Host 'docker-compose exec db psql -U postgres -d postgres -c "SELECT * FROM midtrans_transactions ORDER BY created_at DESC LIMIT 5;"' -ForegroundColor White
Write-Host "`nCheck payments table:" -ForegroundColor Yellow
Write-Host 'docker-compose exec db psql -U postgres -d postgres -c "SELECT payment_id, amount, status, payment_method, transaction_id, created_at FROM payments ORDER BY created_at DESC LIMIT 5;"' -ForegroundColor White

Write-Host "`n=== Quick Database Check ===" -ForegroundColor Cyan
Write-Host "Checking recent transactions..." -ForegroundColor Yellow

# Check database
try {
    $dbCheck = docker-compose -f "deployment/docker-compose.yaml" exec -T db psql -U postgres -d postgres -c "SELECT COUNT(*) as total_payments FROM payments;"
    Write-Host "Database connection successful!" -ForegroundColor Green
    Write-Host $dbCheck -ForegroundColor White
} catch {
    Write-Host "❌ Could not connect to database" -ForegroundColor Red
}

Write-Host "`n=== Live Callback Testing ===" -ForegroundColor Cyan
Write-Host "To test with actual Midtrans callbacks:" -ForegroundColor Yellow
Write-Host "1. Install ngrok: https://ngrok.com" -ForegroundColor White
Write-Host "2. Run: ngrok http 8001" -ForegroundColor White
Write-Host "3. Copy the HTTPS URL (e.g., https://abc123.ngrok.io)" -ForegroundColor White
Write-Host "4. Update webhook URL in Midtrans dashboard to: https://abc123.ngrok.io/v1/midtrans/callback" -ForegroundColor White
Write-Host "5. Make a test payment and watch the logs" -ForegroundColor White

Write-Host "`nScript completed!" -ForegroundColor Green

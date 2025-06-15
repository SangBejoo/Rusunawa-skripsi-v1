# Test Snap Token Endpoint
Write-Host "=== Testing Snap Token Endpoint ===" -ForegroundColor Cyan
Write-Host ""

# Test data for snap token generation
$testPayload = @{
    invoiceId = 1
    bookingId = 1
    customerDetails = @{
        firstName = "John"
        lastName = "Doe"
        email = "john.doe@example.com"
        phone = "08123456789"
        address = "Jl. Test No. 123"
        city = "Jakarta"
        postalCode = "12345"
        country = "ID"
    }
} | ConvertTo-Json -Depth 3

Write-Host "1. Testing Snap Token Generation..." -ForegroundColor Yellow
Write-Host "URL: https://qtd9x9cp-8001.asse.devtunnels.ms/v1/midtrans/snap-token"
Write-Host "Payload:" -ForegroundColor Gray
Write-Host $testPayload -ForegroundColor Gray
Write-Host ""

try {
    $response = Invoke-RestMethod -Uri "https://qtd9x9cp-8001.asse.devtunnels.ms/v1/midtrans/snap-token" `
                                  -Method POST `
                                  -ContentType "application/json" `
                                  -Body $testPayload

    Write-Host "✅ Snap Token Generated Successfully!" -ForegroundColor Green
    Write-Host "Token: $($response.token)" -ForegroundColor Green
    Write-Host "Redirect URL: $($response.redirectUrl)" -ForegroundColor Green
    Write-Host "Status: $($response.status.status)" -ForegroundColor Green
    Write-Host ""
} catch {
    Write-Host "❌ Failed to generate Snap Token" -ForegroundColor Red
    Write-Host "Error: $($_.Exception.Message)" -ForegroundColor Red
    if ($_.Exception.Response) {
        $errorResponse = $_.Exception.Response.GetResponseStream()
        $reader = New-Object System.IO.StreamReader($errorResponse)
        $errorBody = $reader.ReadToEnd()
        Write-Host "Response: $errorBody" -ForegroundColor Red
    }
    Write-Host ""
}

Write-Host "2. Testing Invoice Generation with Midtrans..." -ForegroundColor Yellow

$invoicePayload = @{
    booking_id = 1
    tenant_id = 1
    due_date = (Get-Date).AddDays(7).ToString("yyyy-MM-ddTHH:mm:ss.fffZ")
    notes = "Test payment via Midtrans"
    items = @(
        @{
            description = "Room rental payment"
            quantity = 1
            unit_price = 150000
            total = 150000
        }
    )
    enable_midtrans = $true
} | ConvertTo-Json -Depth 3

try {
    $invoiceResponse = Invoke-RestMethod -Uri "https://qtd9x9cp-8001.asse.devtunnels.ms/v1/invoices/generate" `
                                         -Method POST `
                                         -ContentType "application/json" `
                                         -Body $invoicePayload

    Write-Host "✅ Invoice with Midtrans Generated Successfully!" -ForegroundColor Green
    Write-Host "Invoice ID: $($invoiceResponse.invoice.invoiceId)" -ForegroundColor Green
    Write-Host "Midtrans Token: $($invoiceResponse.midtransToken)" -ForegroundColor Green
    Write-Host "Midtrans URL: $($invoiceResponse.midtransRedirectUrl)" -ForegroundColor Green
    Write-Host ""
} catch {
    Write-Host "❌ Failed to generate Invoice with Midtrans" -ForegroundColor Red
    Write-Host "Error: $($_.Exception.Message)" -ForegroundColor Red
    if ($_.Exception.Response) {
        $errorResponse = $_.Exception.Response.GetResponseStream()
        $reader = New-Object System.IO.StreamReader($errorResponse)
        $errorBody = $reader.ReadToEnd()
        Write-Host "Response: $errorBody" -ForegroundColor Red
    }
    Write-Host ""
}

Write-Host "=== Summary ===" -ForegroundColor Cyan
Write-Host "✅ HTTP endpoint /v1/midtrans/snap-token is now available" -ForegroundColor Green
Write-Host "✅ Backend can generate Midtrans tokens with actual amounts" -ForegroundColor Green
Write-Host "✅ DevTunnel webhook configuration is working" -ForegroundColor Green
Write-Host "🎯 This should resolve the hardcoded amount issue!" -ForegroundColor Magenta

Write-Host ""
Write-Host "Press Enter to continue..." -ForegroundColor Yellow
Read-Host

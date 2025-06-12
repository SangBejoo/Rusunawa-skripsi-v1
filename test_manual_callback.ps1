# Manual Midtrans Callback Test
# Simulasi callback yang dikirim oleh Midtrans setelah payment sukses

$callbackData = @{
    order_id = "ORDER-1-e56d4173"
    status_code = "200"
    transaction_status = "settlement"
    transaction_id = "c596d293-5f1d-403c-8747-f53afb8cc879"
    payment_type = "gopay"
    gross_amount = "1800000.00"
    transaction_time = "2025-01-20 15:30:00"
    signature_key = "test-signature-key"
    fraud_status = "accept"
    currency = "IDR"
    merchant_id = "G793700637"
} | ConvertTo-Json

Write-Host "Sending callback to backend..."
Write-Host "Data: $callbackData"

try {
    $response = Invoke-WebRequest -Uri "http://localhost:8001/v1/midtrans/callback" -Method POST -Headers @{"Content-Type"="application/json"} -Body $callbackData
    Write-Host "Status Code: $($response.StatusCode)"
    Write-Host "Response: $($response.Content)"
} catch {
    Write-Host "Error: $($_.Exception.Message)"
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "Error Response: $responseBody"
    }
}

# Quick API Health Check
$baseUrl = "http://localhost:8001/v1"

Write-Host "🔍 Testing API Health..." -ForegroundColor Cyan

try {
    $healthResponse = Invoke-RestMethod -Uri "$baseUrl/health" -Method GET -TimeoutSec 5
    Write-Host "✅ API is healthy!" -ForegroundColor Green
    Write-Host "Response: $($healthResponse | ConvertTo-Json)" -ForegroundColor Gray
} catch {
    Write-Host "❌ API health check failed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Make sure your backend is running on localhost:8001" -ForegroundColor Yellow
    exit 1
}

Write-Host "`n🔍 Testing Issues endpoint..." -ForegroundColor Cyan

try {
    $issuesResponse = Invoke-RestMethod -Uri "$baseUrl/issues" -Method GET -TimeoutSec 5
    Write-Host "✅ Issues endpoint is accessible!" -ForegroundColor Green
    Write-Host "Current issues count: $($issuesResponse.issues.Count)" -ForegroundColor Yellow
} catch {
    Write-Host "❌ Issues endpoint failed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Error details: $($_.ErrorDetails.Message)" -ForegroundColor Red
}

Write-Host "`n🚀 Backend is ready for testing!" -ForegroundColor Green

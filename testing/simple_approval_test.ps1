# Simple Booking Approval Test
Write-Host "Testing Booking Approval for wakil_direktorat" -ForegroundColor Cyan

$baseUrl = "http://localhost:8001"
$bookingId = 1

# Login credentials
$credentials = @{
    email = "ayub@gmail.com"
    password = "123456"
}

$headers = @{
    "Content-Type" = "application/json"
    "Accept" = "application/json"
}

# Step 1: Login
Write-Host "Step 1: Authenticating..." -ForegroundColor Yellow
try {
    $loginResponse = Invoke-RestMethod -Uri "$baseUrl/v1/auth/login" -Method POST -Headers $headers -Body ($credentials | ConvertTo-Json)
    if ($loginResponse.token) {
        Write-Host "✅ Login successful" -ForegroundColor Green
        $token = $loginResponse.token
        Write-Host "User: $($loginResponse.user.full_name) Role: $($loginResponse.user.role)" -ForegroundColor Green
    } else {
        Write-Host "❌ Login failed - no token" -ForegroundColor Red
        exit 1
    }
} catch {
    Write-Host "❌ Login failed: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

# Step 2: Approve booking
Write-Host "`nStep 2: Approving booking ID $bookingId..." -ForegroundColor Yellow

$authHeaders = @{
    "Content-Type" = "application/json"
    "Accept" = "application/json"
    "Authorization" = "Bearer $token"
}

$approvalData = @{
    booking_id = $bookingId
    approved = $true
    comments = "Approved by wakil_direktorat ayub"
}

try {
    $approvalResponse = Invoke-RestMethod -Uri "$baseUrl/v1/bookings/$bookingId/approve" -Method POST -Headers $authHeaders -Body ($approvalData | ConvertTo-Json)
    
    Write-Host "✅ Approval successful!" -ForegroundColor Green
    Write-Host "Status: $($approvalResponse.status.status)" -ForegroundColor Green
    Write-Host "Message: $($approvalResponse.status.message)" -ForegroundColor Green
    
} catch {
    Write-Host "❌ Approval failed: $($_.Exception.Message)" -ForegroundColor Red
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "Response: $responseBody" -ForegroundColor Red
    }
}

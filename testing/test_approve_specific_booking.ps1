# Test Booking Approval for Specific Booking ID 1
# Using wakil_direktorat user: ayub@gmail.com

Write-Host "🔒 Testing Booking Approval for Booking ID 1" -ForegroundColor Cyan
Write-Host "=============================================" -ForegroundColor Cyan

# Server configuration
$baseUrl = "http://localhost:8001"

# Wakil Direktorat credentials
$wakilCredentials = @{
    email = "ayub@gmail.com"
    password = "123456"
}

# Test data
$bookingId = 1

function Get-AuthToken {
    param($credentials)
    
    Write-Host "🔑 Getting auth token for $($credentials.email)..." -ForegroundColor Yellow
    
    $headers = @{
        "Content-Type" = "application/json"
        "Accept" = "application/json"
    }
    
    try {
        $response = Invoke-RestMethod -Uri "$baseUrl/v1/auth/login" -Method POST -Headers $headers -Body ($credentials | ConvertTo-Json) -ErrorAction Stop
        
        if ($response.token) {
            Write-Host "   ✅ Token received successfully" -ForegroundColor Green
            Write-Host "   User: $($response.user.full_name) ($($response.user.role))" -ForegroundColor Green
            return $response.token
        } else {
            Write-Host "   ❌ No token in response" -ForegroundColor Red
            Write-Host "   Response: $($response | ConvertTo-Json -Depth 3)" -ForegroundColor Red
            return $null
        }
    } catch {
        Write-Host "   ❌ Authentication failed: $($_.Exception.Message)" -ForegroundColor Red
        if ($_.Exception.Response) {
            $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
            $responseBody = $reader.ReadToEnd()
            Write-Host "   Response body: $responseBody" -ForegroundColor Red
        }
        return $null
    }
}

function Get-BookingDetails {
    param($bookingId, $authToken)
    
    Write-Host "📋 Getting booking details for ID $bookingId..." -ForegroundColor Yellow
    
    $headers = @{
        "Content-Type" = "application/json"
        "Accept" = "application/json"
        "Authorization" = "Bearer $authToken"
    }
    
    try {
        $response = Invoke-RestMethod -Uri "$baseUrl/v1/bookings/$bookingId" -Method GET -Headers $headers -ErrorAction Stop
        
        if ($response.booking) {
            Write-Host "   ✅ Booking found:" -ForegroundColor Green
            Write-Host "   Status: $($response.booking.status)" -ForegroundColor Green
            Write-Host "   Payment Status: $($response.booking.payment_status)" -ForegroundColor Green
            Write-Host "   Total Amount: $($response.booking.total_amount)" -ForegroundColor Green
            Write-Host "   Check-in: $($response.booking.check_in_date)" -ForegroundColor Green
            Write-Host "   Check-out: $($response.booking.check_out_date)" -ForegroundColor Green
            return $response.booking
        } else {
            Write-Host "   ❌ Booking not found in response" -ForegroundColor Red
            return $null
        }
    } catch {
        Write-Host "   ❌ Failed to get booking details: $($_.Exception.Message)" -ForegroundColor Red
        return $null
    }
}

function Approve-Booking {
    param($bookingId, $authToken)
    
    Write-Host "✅ Approving booking ID $bookingId..." -ForegroundColor Yellow
    
    $headers = @{
        "Content-Type" = "application/json"
        "Accept" = "application/json"
        "Authorization" = "Bearer $authToken"
    }
    
    $approvalRequest = @{
        booking_id = [int]$bookingId
        approved = $true
        comments = "Approved by wakil_direktorat ayub - all requirements met"
    }
    
    try {
        Write-Host "   📤 Sending approval request..." -ForegroundColor Gray
        Write-Host "   Request body: $($approvalRequest | ConvertTo-Json)" -ForegroundColor Gray
        
        $response = Invoke-RestMethod -Uri "$baseUrl/v1/bookings/$bookingId/approve" -Method POST -Headers $headers -Body ($approvalRequest | ConvertTo-Json) -ErrorAction Stop
        
        Write-Host "   ✅ Approval request successful!" -ForegroundColor Green
        Write-Host "   Status: $($response.status.status)" -ForegroundColor Green
        Write-Host "   Message: $($response.status.message)" -ForegroundColor Green
        
        if ($response.approval) {
            Write-Host "   Approval Details:" -ForegroundColor Green
            Write-Host "   - Approved: $($response.approval.approved)" -ForegroundColor Green
            Write-Host "   - Approved By: $($response.approval.approved_by_user_id)" -ForegroundColor Green
            Write-Host "   - Comments: $($response.approval.comments)" -ForegroundColor Green
        }
        
        return $true
    } catch {
        Write-Host "   ❌ Approval failed: $($_.Exception.Message)" -ForegroundColor Red
        if ($_.Exception.Response) {
            $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
            $responseBody = $reader.ReadToEnd()
            Write-Host "   Response body: $responseBody" -ForegroundColor Red
        }
        return $false
    }
}

function Test-ServerHealth {
    Write-Host "🌐 Testing server health..." -ForegroundColor Yellow
    
    try {
        $response = Invoke-RestMethod -Uri "$baseUrl/v1/health" -Method GET -ErrorAction Stop
        Write-Host "   ✅ Server is healthy: $($response.status)" -ForegroundColor Green
        return $true
    } catch {
        Write-Host "   ❌ Server health check failed: $($_.Exception.Message)" -ForegroundColor Red
        return $false
    }
}

# Main execution
Write-Host "`n🚀 Starting Booking Approval Test" -ForegroundColor Magenta
Write-Host "=================================" -ForegroundColor Magenta

# Step 1: Health check
if (-not (Test-ServerHealth)) {
    Write-Host "`n❌ Server is not responding. Please check if the application is running." -ForegroundColor Red
    exit 1
}

# Step 2: Authenticate as wakil_direktorat
Write-Host "`n🔐 Authenticating as wakil_direktorat..." -ForegroundColor Magenta
$authToken = Get-AuthToken $wakilCredentials

if (-not $authToken) {
    Write-Host "`n❌ Authentication failed. Cannot proceed with approval." -ForegroundColor Red
    exit 1
}

# Step 3: Get current booking details
Write-Host "`n📊 Getting current booking status..." -ForegroundColor Magenta
$booking = Get-BookingDetails $bookingId $authToken

if (-not $booking) {
    Write-Host "`n❌ Could not retrieve booking details. Cannot proceed with approval." -ForegroundColor Red
    exit 1
}

# Step 4: Approve the booking
Write-Host "`n🎯 Attempting to approve booking..." -ForegroundColor Magenta
$approvalSuccess = Approve-Booking $bookingId $authToken

# Step 5: Verify approval by getting updated booking details
if ($approvalSuccess) {
    Write-Host "`n🔍 Verifying approval by checking updated booking status..." -ForegroundColor Magenta
    $updatedBooking = Get-BookingDetails $bookingId $authToken
    
    if ($updatedBooking -and $updatedBooking.status -eq "approved") {
        Write-Host "`n🎉 SUCCESS! Booking has been approved successfully." -ForegroundColor Green
        Write-Host "✅ Booking Status: $($updatedBooking.status)" -ForegroundColor Green
        Write-Host "✅ Approved By: User ID $($updatedBooking.approved_by_user_id)" -ForegroundColor Green
        Write-Host "✅ Approval Time: $($updatedBooking.approved_at)" -ForegroundColor Green
    } else {
        Write-Host "`n⚠️ Approval request was sent but booking status may not have updated yet." -ForegroundColor Yellow
    }
} else {
    Write-Host "`n❌ FAILED! Booking approval was not successful." -ForegroundColor Red
}

Write-Host "`n📋 Test Summary:" -ForegroundColor Magenta
Write-Host "===============" -ForegroundColor Magenta
Write-Host "Server Health: ✅ PASS" -ForegroundColor Green
Write-Host "Authentication: $(if ($authToken) { '✅ PASS' } else { '❌ FAIL' })" -ForegroundColor $(if ($authToken) { 'Green' } else { 'Red' })
Write-Host "Booking Details: $(if ($booking) { '✅ PASS' } else { '❌ FAIL' })" -ForegroundColor $(if ($booking) { 'Green' } else { 'Red' })
Write-Host "Approval Action: $(if ($approvalSuccess) { '✅ PASS' } else { '❌ FAIL' })" -ForegroundColor $(if ($approvalSuccess) { 'Green' } else { 'Red' })

if ($approvalSuccess) {
    Write-Host "`n🎊 RBAC Test Result: SUCCESS - wakil_direktorat can approve bookings!" -ForegroundColor Green
} else {
    Write-Host "`n💥 RBAC Test Result: FAILED - Check implementation" -ForegroundColor Red
}

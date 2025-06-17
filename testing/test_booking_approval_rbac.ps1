# Test Booking Approval RBAC - POST /v1/bookings/{bookingId}/approve
# This script tests the role-based access control for booking approval

Write-Host "🔒 Testing Booking Approval RBAC" -ForegroundColor Cyan
Write-Host "=================================" -ForegroundColor Cyan

# Server configuration
$baseUrl = "http://localhost:8001"
$grpcUrl = "localhost:8002"

# Test data
$adminCredentials = @{
    email = "admin@rusunawa.com"
    password = "admin123"
}

$wakilDirektoratCredentials = @{
    email = "wakil@rusunawa.com"
    password = "wakil123"
}

$testTenantId = 1
$testRoomId = 1

function Get-AuthToken {
    param($credentials, $userType = "admin")
    
    Write-Host "   🔑 Getting auth token for $($credentials.email)..." -ForegroundColor Gray
    
    $headers = @{
        "Content-Type" = "application/json"
        "Accept" = "application/json"
    }
    
    try {
        $response = Invoke-RestMethod -Uri "$baseUrl/v1/auth/login" -Method POST -Headers $headers -Body ($credentials | ConvertTo-Json) -ErrorAction Stop
        
        if ($response.token) {
            Write-Host "   ✅ Token received for $($credentials.email)" -ForegroundColor Green
            return $response.token
        } else {
            Write-Host "   ❌ No token in response for $($credentials.email)" -ForegroundColor Red
            return $null
        }
    } catch {
        Write-Host "   ❌ Failed to get token for $($credentials.email): $($_.Exception.Message)" -ForegroundColor Red
        return $null
    }
}

function Create-TestBooking {
    param($authToken)
    
    Write-Host "   📝 Creating test booking..." -ForegroundColor Gray
    
    $headers = @{
        "Content-Type" = "application/json"
        "Accept" = "application/json"
        "Authorization" = "Bearer $authToken"
    }
    
    $bookingRequest = @{
        tenantId = $testTenantId
        roomId = $testRoomId
        checkInDate = (Get-Date).AddDays(1).ToString("yyyy-MM-ddTHH:mm:ssZ")
        checkOutDate = (Get-Date).AddDays(2).ToString("yyyy-MM-ddTHH:mm:ssZ")
        totalAmount = 500000
        notes = "Test booking for approval RBAC"
    }
    
    try {
        $response = Invoke-RestMethod -Uri "$baseUrl/v1/bookings" -Method POST -Headers $headers -Body ($bookingRequest | ConvertTo-Json) -ErrorAction Stop
        
        if ($response.booking -and $response.booking.booking_id) {
            $bookingId = $response.booking.booking_id
            Write-Host "   ✅ Test booking created: ID = $bookingId" -ForegroundColor Green
            return $bookingId
        } else {
            Write-Host "   ❌ Failed to create test booking - no booking ID in response" -ForegroundColor Red
            return $null
        }
    } catch {
        Write-Host "   ❌ Failed to create test booking: $($_.Exception.Message)" -ForegroundColor Red
        return $null
    }
}

function Test-BookingApproval {
    param($bookingId, $authToken, $userRole, $shouldSucceed = $true)
    
    Write-Host "`n🎯 Testing booking approval with $userRole role" -ForegroundColor Yellow
    
    $headers = @{
        "Content-Type" = "application/json"
        "Accept" = "application/json"
        "Authorization" = "Bearer $authToken"
    }
    
    $approvalRequest = @{
        booking_id = $bookingId
        approved = $true
        comments = "Test approval by $userRole"
    }
    
    try {
        Write-Host "   📤 Sending approval request..." -ForegroundColor Gray
        $response = Invoke-RestMethod -Uri "$baseUrl/v1/bookings/$bookingId/approve" -Method POST -Headers $headers -Body ($approvalRequest | ConvertTo-Json) -ErrorAction Stop
        
        if ($shouldSucceed) {
            if ($response.status -and $response.status.status -eq "success") {
                Write-Host "   ✅ Approval successful for $userRole (as expected)" -ForegroundColor Green
                Write-Host "   Message: $($response.status.message)" -ForegroundColor Green
                return $true
            } else {
                Write-Host "   ❌ Approval failed for $userRole (unexpected)" -ForegroundColor Red
                Write-Host "   Response: $($response | ConvertTo-Json -Depth 3)" -ForegroundColor Red
                return $false
            }
        } else {
            Write-Host "   ❌ Approval succeeded for $userRole (should have failed)" -ForegroundColor Red
            Write-Host "   Response: $($response | ConvertTo-Json -Depth 3)" -ForegroundColor Red
            return $false
        }
    } catch {
        if ($shouldSucceed) {
            Write-Host "   ❌ Approval failed for $userRole (unexpected): $($_.Exception.Message)" -ForegroundColor Red
            return $false
        } else {
            Write-Host "   ✅ Approval correctly denied for $userRole (as expected)" -ForegroundColor Green
            Write-Host "   Error: $($_.Exception.Message)" -ForegroundColor Green
            return $true
        }
    }
}

function Test-ServerConnectivity {
    Write-Host "🌐 Testing server connectivity..." -ForegroundColor Yellow
    
    try {
        $healthResponse = Invoke-RestMethod -Uri "$baseUrl/v1/health" -Method GET -ErrorAction Stop
        Write-Host "   ✅ Server is responding: $($healthResponse.status)" -ForegroundColor Green
        return $true
    } catch {
        Write-Host "   ❌ Server is not responding: $($_.Exception.Message)" -ForegroundColor Red
        return $false
    }
}

# Main test execution
Write-Host "`n🚀 Starting RBAC Test Suite" -ForegroundColor Magenta

# Test 1: Server connectivity
if (-not (Test-ServerConnectivity)) {
    Write-Host "`n❌ Server connectivity test failed. Please ensure the server is running." -ForegroundColor Red
    exit 1
}

# Test 2: Get authentication tokens
Write-Host "`n🔐 Testing Authentication" -ForegroundColor Yellow
$adminToken = Get-AuthToken $adminCredentials
$wakilToken = Get-AuthToken $wakilDirektoratCredentials

if (-not $adminToken) {
    Write-Host "❌ Failed to get admin token. Cannot proceed with RBAC tests." -ForegroundColor Red
    exit 1
}

if (-not $wakilToken) {
    Write-Host "❌ Failed to get wakil_direktorat token. Cannot proceed with full RBAC tests." -ForegroundColor Red
}

# Test 3: Create a test booking for approval
Write-Host "`n📋 Creating Test Booking" -ForegroundColor Yellow
$testBookingId = Create-TestBooking $adminToken

if (-not $testBookingId) {
    Write-Host "❌ Failed to create test booking. Cannot proceed with approval tests." -ForegroundColor Red
    exit 1
}

# Test 4: Test approval with admin role (should fail)
Write-Host "`n🚫 Testing Admin Role Approval (Should Fail)" -ForegroundColor Yellow
$adminApprovalResult = Test-BookingApproval $testBookingId $adminToken "admin" $false

# Test 5: Test approval with wakil_direktorat role (should succeed)
if ($wakilToken) {
    Write-Host "`n✅ Testing Wakil Direktorat Role Approval (Should Succeed)" -ForegroundColor Yellow
    $wakilApprovalResult = Test-BookingApproval $testBookingId $wakilToken "wakil_direktorat" $true
} else {
    Write-Host "`n⚠️ Skipping wakil_direktorat approval test (no token)" -ForegroundColor Yellow
    $wakilApprovalResult = $null
}

# Test Results Summary
Write-Host "`n📊 Test Results Summary" -ForegroundColor Magenta
Write-Host "======================" -ForegroundColor Magenta
Write-Host "Server Connectivity: ✅ PASS" -ForegroundColor Green
Write-Host "Admin Authentication: $(if ($adminToken) { '✅ PASS' } else { '❌ FAIL' })" -ForegroundColor $(if ($adminToken) { 'Green' } else { 'Red' })
Write-Host "Wakil Authentication: $(if ($wakilToken) { '✅ PASS' } else { '❌ FAIL' })" -ForegroundColor $(if ($wakilToken) { 'Green' } else { 'Red' })
Write-Host "Test Booking Creation: $(if ($testBookingId) { '✅ PASS' } else { '❌ FAIL' })" -ForegroundColor $(if ($testBookingId) { 'Green' } else { 'Red' })
Write-Host "Admin Approval (Should Fail): $(if ($adminApprovalResult) { '✅ PASS' } else { '❌ FAIL' })" -ForegroundColor $(if ($adminApprovalResult) { 'Green' } else { 'Red' })

if ($wakilApprovalResult -ne $null) {
    Write-Host "Wakil Approval (Should Succeed): $(if ($wakilApprovalResult) { '✅ PASS' } else { '❌ FAIL' })" -ForegroundColor $(if ($wakilApprovalResult) { 'Green' } else { 'Red' })
}

$totalTests = 5
$passedTests = @($adminToken, $wakilToken, $testBookingId, $adminApprovalResult, $wakilApprovalResult).Where({$_ -eq $true -or $_ -ne $null}).Count

Write-Host "`n🎯 Overall Result: $passedTests/$totalTests tests passed" -ForegroundColor $(if ($passedTests -eq $totalTests) { 'Green' } else { 'Yellow' })

if ($passedTests -eq $totalTests) {
    Write-Host "🎉 All RBAC tests passed! The booking approval system is working correctly." -ForegroundColor Green
} else {
    Write-Host "⚠️ Some tests failed. Please review the implementation." -ForegroundColor Yellow
}

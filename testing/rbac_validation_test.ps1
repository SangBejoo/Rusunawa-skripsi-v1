# RBAC Role-Based Access Control Validation Test
# Tests that only wakil_direktorat can approve bookings, payments, and documents
# while admin can only manage but not approve

param(
    [string]$BaseURL = "http://localhost:8080",
    [string]$ConfigFile = ".env"
)

Write-Host "=== RBAC VALIDATION TEST ===" -ForegroundColor Cyan
Write-Host "Testing Role-Based Access Control Implementation" -ForegroundColor Cyan
Write-Host ""

# Load environment variables
if (Test-Path $ConfigFile) {
    Get-Content $ConfigFile | ForEach-Object {
        if ($_ -match '^([^#][^=]+)=(.*)$') {
            [Environment]::SetEnvironmentVariable($matches[1], $matches[2])
        }
    }
}

# Test data setup
$testRoles = @{
    "admin" = @{
        "email" = "admin@test.com"
        "password" = "admin123"
        "role" = "admin"
        "canApprove" = $false
        "canManage" = $true
    }
    "wakil_direktorat" = @{
        "email" = "wakil@test.com" 
        "password" = "wakil123"
        "role" = "wakil_direktorat"
        "canApprove" = $true
        "canManage" = $true
    }
    "penyewa" = @{
        "email" = "penyewa@test.com"
        "password" = "penyewa123"
        "role" = "penyewa"
        "canApprove" = $false
        "canManage" = $false
    }
}

# Approval endpoints to test
$approvalEndpoints = @(
    @{
        "name" = "Booking Approval"
        "endpoint" = "/v1/bookings/1/approve"
        "method" = "POST"
        "body" = @{
            "booking_id" = 1
            "approved" = $true
            "comments" = "RBAC test approval"
        }
        "grpcMethod" = "ApproveBooking"
    },
    @{
        "name" = "Payment Verification"
        "endpoint" = "/v1/payments/1/verify"
        "method" = "POST"
        "body" = @{
            "payment_id" = 1
            "approved" = $true
            "verification_notes" = "RBAC test verification"
        }
        "grpcMethod" = "VerifyManualPayment"
    },
    @{
        "name" = "Document Review"
        "endpoint" = "/v1/documents/1/review"
        "method" = "POST"
        "body" = @{
            "document_id" = 1
            "approved" = $true
            "notes" = "RBAC test review"
        }
        "grpcMethod" = "ReviewDocument"
    },
    @{
        "name" = "Batch Document Approval"
        "endpoint" = "/v1/documents/batch-approve"
        "method" = "POST"
        "body" = @{
            "document_ids" = @(1, 2)
            "approved" = $true
            "notes" = "RBAC batch test"
        }
        "grpcMethod" = "BatchApproveDocuments"
    }
)

# Management endpoints to test (should work for admin and wakil_direktorat)
$managementEndpoints = @(
    @{
        "name" = "Tenant Management"
        "endpoint" = "/v1/tenants"
        "method" = "GET"
        "grpcMethod" = "GetTenants"
    },
    @{
        "name" = "Room Management"
        "endpoint" = "/v1/rooms"
        "method" = "GET"
        "grpcMethod" = "GetRooms"
    },
    @{
        "name" = "Booking Management"
        "endpoint" = "/v1/bookings"
        "method" = "GET"
        "grpcMethod" = "GetBookings"
    },
    @{
        "name" = "Payment Management"
        "endpoint" = "/v1/payments"
        "method" = "GET"
        "grpcMethod" = "GetPayments"
    }
)

# Function to login and get token
function Get-AuthToken {
    param(
        [string]$Email,
        [string]$Password,
        [string]$BaseURL
    )
    
    try {
        $loginData = @{
            email = $Email
            password = $Password
        } | ConvertTo-Json
        
        $response = Invoke-RestMethod -Uri "$BaseURL/v1/auth/login" -Method POST -Body $loginData -ContentType "application/json"
        return $response.token
    }
    catch {
        Write-Host "Login failed for $Email`: $_" -ForegroundColor Red
        return $null
    }
}

# Function to test endpoint with token
function Test-EndpointWithAuth {
    param(
        [string]$URL,
        [string]$Method,
        [string]$Token,
        [hashtable]$Body = $null,
        [string]$TestName
    )
    
    try {
        $headers = @{
            "Authorization" = "Bearer $Token"
            "Content-Type" = "application/json"
        }
        
        $params = @{
            Uri = $URL
            Method = $Method
            Headers = $headers
        }
        
        if ($Body) {
            $params.Body = ($Body | ConvertTo-Json)
        }
        
        $response = Invoke-RestMethod @params
        return @{
            "success" = $true
            "status" = $response.status
            "message" = $response.message
        }
    }
    catch {
        $statusCode = $_.Exception.Response.StatusCode.value__
        return @{
            "success" = $false
            "status" = $statusCode
            "message" = $_.Exception.Message
        }
    }
}

# Main test execution
$testResults = @()

Write-Host "1. Testing Authentication for All Roles" -ForegroundColor Yellow
Write-Host ""

$tokens = @{}
foreach ($role in $testRoles.Keys) {
    $userData = $testRoles[$role]
    Write-Host "Logging in as $role ($($userData.email))..." -NoNewline
    
    $token = Get-AuthToken -Email $userData.email -Password $userData.password -BaseURL $BaseURL
    if ($token) {
        $tokens[$role] = $token
        Write-Host " ✓ Success" -ForegroundColor Green
    } else {
        Write-Host " ✗ Failed" -ForegroundColor Red
    }
}

Write-Host ""
Write-Host "2. Testing Approval Permissions (Only wakil_direktorat should succeed)" -ForegroundColor Yellow
Write-Host ""

foreach ($endpoint in $approvalEndpoints) {
    Write-Host "Testing $($endpoint.name):" -ForegroundColor Cyan
    
    foreach ($role in $testRoles.Keys) {
        $userData = $testRoles[$role]
        $token = $tokens[$role]
        
        if (-not $token) {
            Write-Host "  $role`: No token available" -ForegroundColor Gray
            continue
        }
        
        Write-Host "  Testing $role..." -NoNewline
        
        $result = Test-EndpointWithAuth -URL "$BaseURL$($endpoint.endpoint)" -Method $endpoint.method -Token $token -Body $endpoint.body -TestName "$($endpoint.name) - $role"
        
        # Expected behavior
        $shouldSucceed = $userData.canApprove
        
        if ($shouldSucceed -and $result.success) {
            Write-Host " ✓ Correctly allowed" -ForegroundColor Green
            $testStatus = "PASS"
        } elseif (-not $shouldSucceed -and -not $result.success) {
            Write-Host " ✓ Correctly denied" -ForegroundColor Green  
            $testStatus = "PASS"
        } elseif ($shouldSucceed -and -not $result.success) {
            Write-Host " ✗ Incorrectly denied" -ForegroundColor Red
            $testStatus = "FAIL"
        } else {
            Write-Host " ✗ Incorrectly allowed" -ForegroundColor Red
            $testStatus = "FAIL"
        }
        
        $testResults += @{
            "Test" = "$($endpoint.name) - $role"
            "Expected" = if ($shouldSucceed) { "Allow" } else { "Deny" }
            "Actual" = if ($result.success) { "Allow" } else { "Deny" }
            "Status" = $testStatus
            "Details" = $result.message
        }
    }
    Write-Host ""
}

Write-Host "3. Testing Management Permissions (admin and wakil_direktorat should succeed)" -ForegroundColor Yellow
Write-Host ""

foreach ($endpoint in $managementEndpoints) {
    Write-Host "Testing $($endpoint.name):" -ForegroundColor Cyan
    
    foreach ($role in $testRoles.Keys) {
        $userData = $testRoles[$role]
        $token = $tokens[$role]
        
        if (-not $token) {
            Write-Host "  $role`: No token available" -ForegroundColor Gray
            continue
        }
        
        Write-Host "  Testing $role..." -NoNewline
        
        $result = Test-EndpointWithAuth -URL "$BaseURL$($endpoint.endpoint)" -Method $endpoint.method -Token $token -TestName "$($endpoint.name) - $role"
        
        # Expected behavior
        $shouldSucceed = $userData.canManage
        
        if ($shouldSucceed -and $result.success) {
            Write-Host " ✓ Correctly allowed" -ForegroundColor Green
            $testStatus = "PASS"
        } elseif (-not $shouldSucceed -and -not $result.success) {
            Write-Host " ✓ Correctly denied" -ForegroundColor Green
            $testStatus = "PASS"
        } elseif ($shouldSucceed -and -not $result.success) {
            Write-Host " ✗ Incorrectly denied" -ForegroundColor Red
            $testStatus = "FAIL"
        } else {
            Write-Host " ✗ Incorrectly allowed" -ForegroundColor Red
            $testStatus = "FAIL"
        }
        
        $testResults += @{
            "Test" = "$($endpoint.name) - $role"
            "Expected" = if ($shouldSucceed) { "Allow" } else { "Deny" }
            "Actual" = if ($result.success) { "Allow" } else { "Deny" }
            "Status" = $testStatus
            "Details" = $result.message
        }
    }
    Write-Host ""
}

Write-Host "=== TEST SUMMARY ===" -ForegroundColor Cyan
Write-Host ""

$passCount = ($testResults | Where-Object { $_.Status -eq "PASS" }).Count
$failCount = ($testResults | Where-Object { $_.Status -eq "FAIL" }).Count
$totalCount = $testResults.Count

Write-Host "Total Tests: $totalCount" -ForegroundColor White
Write-Host "Passed: $passCount" -ForegroundColor Green
Write-Host "Failed: $failCount" -ForegroundColor Red
Write-Host "Success Rate: $([math]::Round(($passCount / $totalCount) * 100, 2))%" -ForegroundColor $(if ($failCount -eq 0) { "Green" } else { "Yellow" })

if ($failCount -gt 0) {
    Write-Host ""
    Write-Host "FAILED TESTS:" -ForegroundColor Red
    $testResults | Where-Object { $_.Status -eq "FAIL" } | ForEach-Object {
        Write-Host "  - $($_.Test): Expected $($_.Expected), got $($_.Actual)" -ForegroundColor Red
        Write-Host "    Details: $($_.Details)" -ForegroundColor Gray
    }
}

Write-Host ""
Write-Host "=== RBAC SECURITY VALIDATION ===" -ForegroundColor Cyan
Write-Host "✓ Only wakil_direktorat should be able to approve:" -ForegroundColor Yellow
Write-Host "  - Booking approvals" -ForegroundColor White
Write-Host "  - Payment verifications" -ForegroundColor White  
Write-Host "  - Document reviews" -ForegroundColor White
Write-Host "  - Batch document approvals" -ForegroundColor White
Write-Host ""
Write-Host "✓ Both admin and wakil_direktorat should be able to manage:" -ForegroundColor Yellow
Write-Host "  - View/edit tenants, rooms, bookings, payments" -ForegroundColor White
Write-Host "  - Access management interfaces" -ForegroundColor White
Write-Host ""
Write-Host "✓ penyewa should have no admin access" -ForegroundColor Yellow

# Save detailed results to file
$resultsFile = "rbac_test_results_$(Get-Date -Format 'yyyyMMdd_HHmmss').json"
$testResults | ConvertTo-Json -Depth 3 | Out-File $resultsFile
Write-Host ""
Write-Host "Detailed results saved to: $resultsFile" -ForegroundColor Cyan

Write-Host ""
if ($failCount -eq 0) {
    Write-Host "🎉 ALL RBAC TESTS PASSED! Security implementation is correct." -ForegroundColor Green
    exit 0
} else {
    Write-Host "❌ RBAC TESTS FAILED! Please review the implementation." -ForegroundColor Red
    exit 1
}

# Test Frontend RBAC Response Handling
# This script tests if the frontend properly shows error toasts for admin approval attempts

Write-Host "==============================================="
Write-Host "Testing Frontend RBAC Response Handling"
Write-Host "==============================================="
Write-Host ""

# Test 1: Start the backend server if not running
Write-Host "1. Checking if backend is running..."
try {
    $response = Invoke-RestMethod -Uri "http://localhost:8080/health" -Method GET -TimeoutSec 5
    Write-Host "✓ Backend is running" -ForegroundColor Green
} catch {
    Write-Host "✗ Backend not running. Please start the backend first." -ForegroundColor Red
    Write-Host "Run: cd 'path\to\backend' && go run main.go"
    exit 1
}

Write-Host ""
Write-Host "2. Testing booking approval with admin user..."

# Create test data for admin approval
$adminHeaders = @{
    "Content-Type" = "application/json"
    "Authorization" = "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjozLCJyb2xlIjoiYWRtaW4iLCJleHAiOjIwMDE3MzQ0MjB9.YourTokenHere"
}

$approvalBody = @{
    approverId = 3
    approved = $true
    comments = "Frontend RBAC test"
} | ConvertTo-Json

try {
    $response = Invoke-RestMethod -Uri "http://localhost:8080/api/bookings/1/approve" -Method POST -Headers $adminHeaders -Body $approvalBody
    
    Write-Host "Response received:" -ForegroundColor Yellow
    Write-Host "Status: $($response.status)" -ForegroundColor $(if ($response.status -eq "error") { "Red" } else { "Green" })
    Write-Host "Message: $($response.message)" -ForegroundColor $(if ($response.status -eq "error") { "Red" } else { "Green" })
    
    if ($response.status -eq "error") {
        Write-Host "✓ Backend correctly returns error for admin approval attempt" -ForegroundColor Green
        Write-Host ""
        Write-Host "Expected Frontend Behavior:" -ForegroundColor Yellow
        Write-Host "- Should show 'Access Denied' error toast"
        Write-Host "- Should NOT show 'Success' toast"
        Write-Host "- Error message should be: '$($response.message)'"
    } else {
        Write-Host "✗ Backend should return error for admin approval" -ForegroundColor Red
    }
    
} catch {
    Write-Host "Error testing approval: $($_.Exception.Message)" -ForegroundColor Red
    if ($_.Exception.Response) {
        $reader = [System.IO.StreamReader]::new($_.Exception.Response.GetResponseStream())
        $responseBody = $reader.ReadToEnd()
        Write-Host "Error Response: $responseBody" -ForegroundColor Red
    }
}

Write-Host ""
Write-Host "3. Instructions for manual frontend testing:"
Write-Host "   1. Start the frontend: cd web && npm start"
Write-Host "   2. Login with admin user (role: admin)"
Write-Host "   3. Go to Booking Management page"
Write-Host "   4. Try to approve a booking"
Write-Host "   5. Should see 'Access Denied' error toast instead of 'Success' toast"
Write-Host ""
Write-Host "==============================================="
Write-Host "Test completed"
Write-Host "==============================================="

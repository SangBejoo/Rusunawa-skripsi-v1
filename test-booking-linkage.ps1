# Test script to verify booking linkage in issue reporting
# This script tests if the booking_id is properly saved when reporting issues

Write-Host "=== Testing Issue-Booking Linkage ===" -ForegroundColor Cyan

# Test data
$API_BASE = "http://localhost:8001/v1"
$TENANT_ID = 2
$BOOKING_ID = 1
$USER_ID = 7

Write-Host "1. Testing issue reporting WITH booking linkage..." -ForegroundColor Yellow

# Create issue with booking linkage
$issueWithBooking = @{
    tenantId = $TENANT_ID
    bookingId = $BOOKING_ID
    reportedByUserId = $USER_ID
    description = "Test issue with booking linkage - AC not working in Room Melati"
    priority = "medium"
    category = "hvac"
    estimatedResolutionHours = 24
} | ConvertTo-Json -Depth 3

try {
    $response1 = Invoke-RestMethod -Uri "$API_BASE/issues" -Method POST -Body $issueWithBooking -ContentType "application/json"
    Write-Host "✅ Issue created with booking linkage:" -ForegroundColor Green
    Write-Host "   Issue ID: $($response1.issue.issue_id)" -ForegroundColor White
    Write-Host "   Booking ID: $($response1.issue.booking_id)" -ForegroundColor White
    Write-Host "   Status: $($response1.status.message)" -ForegroundColor White
    
    if ($response1.issue.booking_id -eq $BOOKING_ID) {
        Write-Host "🎉 SUCCESS: Booking ID correctly linked!" -ForegroundColor Green
    } else {
        Write-Host "❌ FAILED: Booking ID not linked (expected: $BOOKING_ID, got: $($response1.issue.booking_id))" -ForegroundColor Red
    }
} catch {
    Write-Host "❌ Error creating issue with booking:" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
}

Write-Host ""
Write-Host "2. Testing issue reporting WITHOUT booking linkage..." -ForegroundColor Yellow

# Create issue without booking linkage
$issueWithoutBooking = @{
    tenantId = $TENANT_ID
    reportedByUserId = $USER_ID
    description = "Test issue without booking linkage - General complaint about noise"
    priority = "low"
    category = "other"
    estimatedResolutionHours = 8
} | ConvertTo-Json -Depth 3

try {
    $response2 = Invoke-RestMethod -Uri "$API_BASE/issues" -Method POST -Body $issueWithoutBooking -ContentType "application/json"
    Write-Host "✅ Issue created without booking linkage:" -ForegroundColor Green
    Write-Host "   Issue ID: $($response2.issue.issue_id)" -ForegroundColor White
    Write-Host "   Booking ID: $($response2.issue.booking_id)" -ForegroundColor White
    Write-Host "   Status: $($response2.status.message)" -ForegroundColor White
    
    if ($null -eq $response2.issue.booking_id -or $response2.issue.booking_id -eq 0) {
        Write-Host "✅ SUCCESS: No booking ID linked (as expected)" -ForegroundColor Green
    } else {
        Write-Host "⚠️  WARNING: Unexpected booking ID linked: $($response2.issue.booking_id)" -ForegroundColor Yellow
    }
} catch {
    Write-Host "❌ Error creating issue without booking:" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
}

Write-Host ""
Write-Host "3. Verifying database state..." -ForegroundColor Yellow

# Check tenant's bookings
try {
    $bookings = Invoke-RestMethod -Uri "$API_BASE/tenants/$TENANT_ID/bookings" -Method GET
    Write-Host "✅ Tenant has $($bookings.bookings.Count) booking(s):" -ForegroundColor Green
    foreach ($booking in $bookings.bookings) {
        Write-Host "   - Booking ID: $($booking.bookingId), Room: $($booking.room.name), Status: $($booking.status)" -ForegroundColor White
    }
} catch {
    Write-Host "❌ Error fetching tenant bookings:" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
}

# Check tenant's issues
try {
    $issues = Invoke-RestMethod -Uri "$API_BASE/issues/tenant/$TENANT_ID" -Method GET
    Write-Host "✅ Tenant has $($issues.issues.Count) issue(s):" -ForegroundColor Green
    foreach ($issue in $issues.issues) {
        $bookingText = if ($issue.booking_id) { "Booking #$($issue.booking_id)" } else { "No booking linked" }
        Write-Host "   - Issue ID: $($issue.issue_id), $bookingText, Status: $($issue.status)" -ForegroundColor White
    }
} catch {
    Write-Host "❌ Error fetching tenant issues:" -ForegroundColor Red
    Write-Host $_.Exception.Message -ForegroundColor Red
}

Write-Host ""
Write-Host "=== Test Complete ===" -ForegroundColor Cyan

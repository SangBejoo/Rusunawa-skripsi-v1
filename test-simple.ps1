# Simple test for issue creation and attachment
$baseUrl = "http://localhost:8001/v1"

Write-Host "=== SIMPLE ISSUE TEST ===" -ForegroundColor Green

# Test basic connectivity
try {
    $health = Invoke-RestMethod -Uri "$baseUrl/health" -Method GET
    Write-Host "✓ API is healthy" -ForegroundColor Green
} catch {
    Write-Host "✗ API is not responding: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

# Create minimal issue
$issueBody = @{
    tenantId = 1
    roomId = 1
    categoryId = 1
    priorityLevel = "medium"
    title = "Simple Test Issue"
    description = "Testing basic issue creation"
    reporterName = "Test User"
    contactInfo = "test@example.com"
} | ConvertTo-Json

try {
    $issue = Invoke-RestMethod -Uri "$baseUrl/issues" -Method POST -Body $issueBody -ContentType "application/json"
    Write-Host "✓ Issue created with ID: $($issue.id)" -ForegroundColor Green
    
    # Get issue details
    $details = Invoke-RestMethod -Uri "$baseUrl/issues/$($issue.id)" -Method GET
    Write-Host "✓ Issue details retrieved" -ForegroundColor Green
    Write-Host "  Status: $($details.status)" -ForegroundColor Cyan
    
    # Test attachment endpoint
    $attachments = Invoke-RestMethod -Uri "$baseUrl/issues/$($issue.id)/attachments" -Method GET
    Write-Host "✓ Attachments endpoint works" -ForegroundColor Green
    Write-Host "  Count: $($attachments.Count)" -ForegroundColor Cyan
    
} catch {
    Write-Host "✗ Error: $($_.Exception.Message)" -ForegroundColor Red
    if ($_.Exception.Response) {
        $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
        $errorContent = $reader.ReadToEnd()
        Write-Host "Details: $errorContent" -ForegroundColor Red
    }
}

Write-Host "=== TEST COMPLETED ===" -ForegroundColor Green

# Test the complete issue lifecycle with multi-image attachments
# Tests: Create issue -> Add progress -> Mark resolved -> Add feedback
# Validates the multi-image attachment API is working end-to-end

$baseUrl = "http://localhost:8001/v1"
$testTenantId = 1
$testRoomId = 1

Write-Host "=== ISSUE LIFECYCLE TEST WITH MULTI-IMAGE ATTACHMENTS ===" -ForegroundColor Green
Write-Host ""

# Create a test image in base64 (minimal 1x1 pixel PNG)
$base64Image = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg=="

# Function to create a unique test image for each step
function Get-TestImage {
    param($stepName)
    return @{
        fileName = "test-$stepName-$(Get-Date -Format 'yyyyMMdd-HHmmss').png"
        fileType = "image/png"
        content = $base64Image
    }
}

# Function to make API calls with error handling
function Invoke-ApiCall {
    param($Method, $Uri, $Body)
    try {
        $response = Invoke-RestMethod -Uri $Uri -Method $Method -Body $Body -ContentType "application/json"
        return $response
    } catch {
        Write-Host "API Error: $($_.Exception.Message)" -ForegroundColor Red
        if ($_.Exception.Response) {
            $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
            $errorContent = $reader.ReadToEnd()
            Write-Host "Error Details: $errorContent" -ForegroundColor Red
        }
        return $null
    }
}

# Step 1: Create an issue with initial report attachment
Write-Host "Step 1: Creating issue with report attachment..." -ForegroundColor Yellow
$reportImage = Get-TestImage "report"
$createIssueBody = @{
    tenantId = $testTenantId
    roomId = $testRoomId
    categoryId = 1
    priorityLevel = "medium"
    title = "Test Issue - Multi-Image Workflow $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')"
    description = "Testing the complete multi-image attachment workflow for issue lifecycle"
    reporterName = "Test User"
    contactInfo = "test@example.com"
    initialAttachments = @(
        @{
            fileName = $reportImage.fileName
            fileType = $reportImage.fileType
            content = $reportImage.content
            attachmentType = "report"
            contextDescription = "Initial issue report with photographic evidence"
            isPrimary = $true
        }
    )
} | ConvertTo-Json -Depth 5

$issue = Invoke-ApiCall -Method "POST" -Uri "$baseUrl/issues" -Body $createIssueBody
if (-not $issue) {
    Write-Host "Failed to create issue. Stopping test." -ForegroundColor Red
    exit 1
}

$issueId = $issue.id
Write-Host "✓ Issue created with ID: $issueId" -ForegroundColor Green
Write-Host ""

# Step 2: Get issue details to verify initial attachment
Write-Host "Step 2: Verifying initial attachments..." -ForegroundColor Yellow
$issueDetails = Invoke-ApiCall -Method "GET" -Uri "$baseUrl/issues/$issueId" -Body $null
if ($issueDetails) {
    Write-Host "✓ Issue details retrieved successfully" -ForegroundColor Green
    Write-Host "  Status: $($issueDetails.status)" -ForegroundColor Cyan
    Write-Host "  Attachments count: $($issueDetails.attachments.Count)" -ForegroundColor Cyan
} else {
    Write-Host "✗ Failed to get issue details" -ForegroundColor Red
}
Write-Host ""

# Step 3: Get issue attachments via dedicated endpoint
Write-Host "Step 3: Getting attachments via dedicated endpoint..." -ForegroundColor Yellow
$attachments = Invoke-ApiCall -Method "GET" -Uri "$baseUrl/issues/$issueId/attachments" -Body $null
if ($attachments) {
    Write-Host "✓ Attachments retrieved via dedicated endpoint" -ForegroundColor Green
    Write-Host "  Count: $($attachments.Count)" -ForegroundColor Cyan
    foreach ($att in $attachments) {
        Write-Host "  - Type: $($att.attachmentType), File: $($att.fileName)" -ForegroundColor Cyan
    }
} else {
    Write-Host "✗ Failed to get attachments via dedicated endpoint" -ForegroundColor Red
}
Write-Host ""

# Step 4: Update status to in_progress with progress attachment
Write-Host "Step 4: Updating status to in_progress with progress attachment..." -ForegroundColor Yellow
$progressImage = Get-TestImage "progress"
$progressUpdateBody = @{
    status = "in_progress"
    notes = "Started working on the issue - documenting progress"
    progressPercentage = 30
    progressAttachments = @(
        @{
            fileName = $progressImage.fileName
            fileType = $progressImage.fileType
            content = $progressImage.content
            attachmentType = "progress"
            contextDescription = "Work in progress - 30% complete"
            isPrimary = $false
        }
    )
} | ConvertTo-Json -Depth 5

$progressUpdate = Invoke-ApiCall -Method "PUT" -Uri "$baseUrl/issues/$issueId/status" -Body $progressUpdateBody
if ($progressUpdate) {
    Write-Host "✓ Status updated to in_progress with progress attachment" -ForegroundColor Green
} else {
    Write-Host "✗ Failed to update status to in_progress" -ForegroundColor Red
}
Write-Host ""

# Step 5: Add another progress update
Write-Host "Step 5: Adding second progress update..." -ForegroundColor Yellow
$progressImage2 = Get-TestImage "progress2"
$progressUpdateBody2 = @{
    status = "in_progress"
    notes = "Significant progress made - almost complete"
    progressPercentage = 80
    progressAttachments = @(
        @{
            fileName = $progressImage2.fileName
            fileType = $progressImage2.fileType
            content = $progressImage2.content
            attachmentType = "progress"
            contextDescription = "Work in progress - 80% complete"
            isPrimary = $false
        }
    )
} | ConvertTo-Json -Depth 5

$progressUpdate2 = Invoke-ApiCall -Method "PUT" -Uri "$baseUrl/issues/$issueId/status" -Body $progressUpdateBody2
if ($progressUpdate2) {
    Write-Host "✓ Second progress update completed" -ForegroundColor Green
} else {
    Write-Host "✗ Failed to add second progress update" -ForegroundColor Red
}
Write-Host ""

# Step 6: Mark as resolved with completion attachment
Write-Host "Step 6: Marking issue as resolved with completion attachment..." -ForegroundColor Yellow
$completionImage = Get-TestImage "completion"
$resolvedUpdateBody = @{
    status = "resolved"
    notes = "Issue has been completely resolved - work finished"
    progressPercentage = 100
    resolvedAt = (Get-Date).ToString("yyyy-MM-ddTHH:mm:ss.fffZ")
    progressAttachments = @(
        @{
            fileName = $completionImage.fileName
            fileType = $completionImage.fileType
            content = $completionImage.content
            attachmentType = "completion"
            contextDescription = "Issue resolution completed - final result"
            isPrimary = $false
        }
    )
} | ConvertTo-Json -Depth 5

$resolvedUpdate = Invoke-ApiCall -Method "PUT" -Uri "$baseUrl/issues/$issueId/status" -Body $resolvedUpdateBody
if ($resolvedUpdate) {
    Write-Host "✓ Issue marked as resolved with completion attachment" -ForegroundColor Green
} else {
    Write-Host "✗ Failed to mark issue as resolved" -ForegroundColor Red
}
Write-Host ""

# Step 7: Add feedback/closure with feedback attachment
Write-Host "Step 7: Adding feedback and closing issue..." -ForegroundColor Yellow
$feedbackImage = Get-TestImage "feedback"
$feedbackUpdateBody = @{
    status = "closed"
    notes = "Issue verified and accepted - closing with satisfaction feedback"
    progressPercentage = 100
    progressAttachments = @(
        @{
            fileName = $feedbackImage.fileName
            fileType = $feedbackImage.fileType
            content = $feedbackImage.content
            attachmentType = "feedback"
            contextDescription = "User feedback and satisfaction confirmation"
            isPrimary = $false
        }
    )
} | ConvertTo-Json -Depth 5

$feedbackUpdate = Invoke-ApiCall -Method "PUT" -Uri "$baseUrl/issues/$issueId/status" -Body $feedbackUpdateBody
if ($feedbackUpdate) {
    Write-Host "✓ Issue closed with feedback attachment" -ForegroundColor Green
} else {
    Write-Host "✗ Failed to close issue with feedback" -ForegroundColor Red
}
Write-Host ""

# Step 8: Final verification - get all attachments
Write-Host "Step 8: Final verification - retrieving all attachments..." -ForegroundColor Yellow
$finalAttachments = Invoke-ApiCall -Method "GET" -Uri "$baseUrl/issues/$issueId/attachments" -Body $null
if ($finalAttachments) {
    Write-Host "✓ Final attachment verification completed" -ForegroundColor Green
    Write-Host "  Total attachments: $($finalAttachments.Count)" -ForegroundColor Cyan
    
    $attachmentsByType = $finalAttachments | Group-Object attachmentType
    foreach ($group in $attachmentsByType) {
        Write-Host "  - $($group.Name): $($group.Count) attachments" -ForegroundColor Cyan
    }
    
    Write-Host ""
    Write-Host "Attachment details:" -ForegroundColor Cyan
    foreach ($att in $finalAttachments) {
        Write-Host "  ID: $($att.id) | Type: $($att.attachmentType) | File: $($att.fileName)" -ForegroundColor Gray
        Write-Host "    Context: $($att.contextDescription)" -ForegroundColor Gray
        Write-Host "    Primary: $($att.isPrimary) | Created: $($att.createdAt)" -ForegroundColor Gray
        Write-Host ""
    }
} else {
    Write-Host "✗ Failed to get final attachments" -ForegroundColor Red
}

# Step 9: Get final issue details
Write-Host "Step 9: Getting final issue details..." -ForegroundColor Yellow
$finalIssueDetails = Invoke-ApiCall -Method "GET" -Uri "$baseUrl/issues/$issueId" -Body $null
if ($finalIssueDetails) {
    Write-Host "✓ Final issue details retrieved" -ForegroundColor Green
    Write-Host "  Final Status: $($finalIssueDetails.status)" -ForegroundColor Cyan
    Write-Host "  Progress: $($finalIssueDetails.progressPercentage)%" -ForegroundColor Cyan
    Write-Host "  Created: $($finalIssueDetails.createdAt)" -ForegroundColor Cyan
    Write-Host "  Resolved: $($finalIssueDetails.resolvedAt)" -ForegroundColor Cyan
    Write-Host "  Status History Count: $($finalIssueDetails.statusHistory.Count)" -ForegroundColor Cyan
} else {
    Write-Host "✗ Failed to get final issue details" -ForegroundColor Red
}

Write-Host ""
Write-Host "=== MULTI-IMAGE ATTACHMENT WORKFLOW TEST COMPLETED ===" -ForegroundColor Green
Write-Host "Issue ID for manual verification: $issueId" -ForegroundColor Yellow
Write-Host ""

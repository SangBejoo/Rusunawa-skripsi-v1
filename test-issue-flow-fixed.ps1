# Fixed Issue Flow Test with Correct Attachment Types
$baseUrl = "http://localhost:8001/v1"
$headers = @{
    "Content-Type" = "application/json"
}

Write-Host "Starting Fixed Issue Flow Test..." -ForegroundColor Green

# Sample base64 image
$sampleImageBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

# Step 1: Create issue with correct attachment type
Write-Host "`nStep 1: Creating issue with correct attachment type..." -ForegroundColor Cyan

$createIssuePayload = @{
    tenant_id = 1
    booking_id = 0
    reported_by_user_id = 1
    description = "Test issue: Broken sink faucet in room 101"
    priority = "high"
    category = "plumbing"
    estimated_resolution_hours = 24
    initial_attachments = @(
        @{
            file_name = "initial-issue-photo.png"
            file_type = "image/png"
            content = $sampleImageBase64
            attachment_type = "report"  # FIXED: Using correct type
            context_description = "Initial issue report - broken faucet"
            is_primary = $true
        }
    )
} | ConvertTo-Json -Depth 3

try {
    $createResponse = Invoke-RestMethod -Uri "$baseUrl/issues" -Method POST -Body $createIssuePayload -Headers $headers
    $issueId = $createResponse.issue.issueId
    Write-Host "Issue created! Issue ID: $issueId" -ForegroundColor Green
} catch {
    Write-Host "Create failed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Error: $($_.ErrorDetails.Message)" -ForegroundColor Red
    exit 1
}

# Step 2: Update to in_progress with correct attachment type
Write-Host "`nStep 2: Updating to in_progress with progress attachment..." -ForegroundColor Cyan

$progressUpdatePayload = @{
    status = "in_progress"
    notes = "Started working on the faucet repair."
    updatedBy = 1
    progressPercentage = 25
    progressAttachments = @(
        @{
            fileName = "progress-photo.png"
            fileType = "image/png"
            content = $sampleImageBase64
            attachmentType = "progress"  # FIXED: Using correct type
            contextDescription = "Work in progress - disassembling old faucet"
            isPrimary = $false
        }
    )
} | ConvertTo-Json -Depth 3

try {
    $progressResponse = Invoke-RestMethod -Uri "$baseUrl/issues/$issueId/status" -Method PUT -Body $progressUpdatePayload -Headers $headers
    Write-Host "Status updated to in_progress!" -ForegroundColor Green
} catch {
    Write-Host "Progress update failed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Error: $($_.ErrorDetails.Message)" -ForegroundColor Red
}

# Step 3: Update to resolved with completion attachment
Write-Host "`nStep 3: Updating to resolved with completion attachment..." -ForegroundColor Cyan

$resolvedUpdatePayload = @{
    status = "resolved"
    notes = "Faucet has been successfully repaired."
    updatedBy = 1
    progressPercentage = 75
    progressAttachments = @(
        @{
            fileName = "completion-evidence.png"
            fileType = "image/png"
            content = $sampleImageBase64
            attachmentType = "completion"  # FIXED: Using correct type
            contextDescription = "Completion evidence - fixed faucet working"
            isPrimary = $false
        }
    )
} | ConvertTo-Json -Depth 3

try {
    $resolvedResponse = Invoke-RestMethod -Uri "$baseUrl/issues/$issueId/status" -Method PUT -Body $resolvedUpdatePayload -Headers $headers
    Write-Host "Status updated to resolved!" -ForegroundColor Green
} catch {
    Write-Host "Resolved update failed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Error: $($_.ErrorDetails.Message)" -ForegroundColor Red
}

# Step 4: Update to closed with feedback attachment
Write-Host "`nStep 4: Updating to closed with feedback attachment..." -ForegroundColor Cyan

$closedUpdatePayload = @{
    status = "closed"
    notes = "Issue verified as resolved by tenant."
    updatedBy = 1
    progressPercentage = 100
    progressAttachments = @(
        @{
            fileName = "feedback-verification.png"
            fileType = "image/png"
            content = $sampleImageBase64
            attachmentType = "feedback"  # FIXED: Using correct type
            contextDescription = "Tenant feedback - confirmed resolution"
            isPrimary = $false
        }
    )
} | ConvertTo-Json -Depth 3

try {
    $closedResponse = Invoke-RestMethod -Uri "$baseUrl/issues/$issueId/status" -Method PUT -Body $closedUpdatePayload -Headers $headers
    Write-Host "Status updated to closed!" -ForegroundColor Green
} catch {
    Write-Host "Closed update failed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Error: $($_.ErrorDetails.Message)" -ForegroundColor Red
}

# Step 5: Test direct attachment upload
Write-Host "`nStep 5: Testing direct attachment upload..." -ForegroundColor Cyan

$directAttachmentPayload = @{
    fileName = "direct-test.png"
    fileType = "image/png"
    content = $sampleImageBase64
    attachmentType = "progress"
    contextDescription = "Direct upload test"
    isPrimary = $false
    uploadedBy = 1
} | ConvertTo-Json

try {
    $directResponse = Invoke-RestMethod -Uri "$baseUrl/issues/$issueId/attachments" -Method POST -Body $directAttachmentPayload -Headers $headers
    Write-Host "Direct attachment uploaded!" -ForegroundColor Green
    Write-Host "Response: $($directResponse | ConvertTo-Json -Depth 2)" -ForegroundColor Gray
} catch {
    Write-Host "Direct upload failed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Error: $($_.ErrorDetails.Message)" -ForegroundColor Red
}

Write-Host "`nFixed Issue Flow Test Completed!" -ForegroundColor Green
Write-Host "Issue ID: $issueId" -ForegroundColor Yellow
Write-Host "Note: Database schema needs 'is_deleted' column fix for attachment retrieval" -ForegroundColor Yellow

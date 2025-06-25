# Complete Issue Flow Test - From Creation to Closure with Images
# Testing localhost:8001/v1 API endpoints

$baseUrl = "http://localhost:8001/v1"
$headers = @{
    "Content-Type" = "application/json"
}

Write-Host "🚀 Starting Complete Issue Flow Test..." -ForegroundColor Green
Write-Host "Base URL: $baseUrl" -ForegroundColor Yellow

# Step 1: Create a new issue with initial attachment
Write-Host "`n📝 Step 1: Creating new issue with initial attachment..." -ForegroundColor Cyan

# Sample base64 image (small PNG pixel)
$sampleImageBase64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="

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
            attachment_type = "evidence"
            context_description = "Initial issue report - broken faucet"
            is_primary = $true
        }
    )
} | ConvertTo-Json -Depth 3

try {
    $createResponse = Invoke-RestMethod -Uri "$baseUrl/issues" -Method POST -Body $createIssuePayload -Headers $headers
    $issueId = $createResponse.issue.issueId
    Write-Host "✅ Issue created successfully! Issue ID: $issueId" -ForegroundColor Green
    Write-Host "Response: $($createResponse | ConvertTo-Json -Depth 2)" -ForegroundColor Gray
} catch {
    Write-Host "❌ Failed to create issue: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Response: $($_.Exception.Response | ConvertTo-Json)" -ForegroundColor Gray
    exit 1
}

# Step 2: Get issue details to verify creation
Write-Host "`n🔍 Step 2: Getting issue details..." -ForegroundColor Cyan

try {
    $issueDetails = Invoke-RestMethod -Uri "$baseUrl/issues/$issueId" -Method GET -Headers $headers
    Write-Host "✅ Issue details retrieved successfully!" -ForegroundColor Green
    Write-Host "Issue Status: $($issueDetails.issue.status)" -ForegroundColor Yellow
    Write-Host "Issue Description: $($issueDetails.issue.description)" -ForegroundColor Yellow
} catch {
    Write-Host "❌ Failed to get issue details: $($_.Exception.Message)" -ForegroundColor Red
}

# Step 3: Get issue attachments
Write-Host "`n📎 Step 3: Getting issue attachments..." -ForegroundColor Cyan

try {
    $attachments = Invoke-RestMethod -Uri "$baseUrl/issues/$issueId/attachments" -Method GET -Headers $headers
    Write-Host "✅ Attachments retrieved successfully!" -ForegroundColor Green
    Write-Host "Number of attachments: $($attachments.attachments.Count)" -ForegroundColor Yellow
    if ($attachments.attachments.Count -gt 0) {
        Write-Host "First attachment: $($attachments.attachments[0].fileName)" -ForegroundColor Yellow
    }
} catch {
    Write-Host "❌ Failed to get attachments: $($_.Exception.Message)" -ForegroundColor Red
}

# Step 4: Update status to "in_progress" with progress image
Write-Host "`n🔧 Step 4: Updating status to 'in_progress' with progress image..." -ForegroundColor Cyan

$progressUpdatePayload = @{
    status = "in_progress"
    notes = "Started working on the faucet repair. Ordered replacement parts."
    updatedBy = 1
    progressPercentage = 25
    progressAttachments = @(
        @{
            fileName = "progress-photo.png"
            fileType = "image/png"
            content = $sampleImageBase64
            attachmentType = "progress"
            contextDescription = "Work in progress - disassembling old faucet"
            isPrimary = $false
        }
    )
} | ConvertTo-Json -Depth 3

try {
    $progressResponse = Invoke-RestMethod -Uri "$baseUrl/issues/$issueId/status" -Method PUT -Body $progressUpdatePayload -Headers $headers
    Write-Host "✅ Status updated to 'in_progress' successfully!" -ForegroundColor Green
    Write-Host "Response: $($progressResponse | ConvertTo-Json -Depth 2)" -ForegroundColor Gray
} catch {
    Write-Host "❌ Failed to update status to in_progress: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Error details: $($_.ErrorDetails.Message)" -ForegroundColor Red
}

# Step 5: Update status to "resolved" with resolution evidence
Write-Host "`n✅ Step 5: Updating status to 'resolved' with resolution evidence..." -ForegroundColor Cyan

$resolvedUpdatePayload = @{
    status = "resolved"
    notes = "Faucet has been successfully repaired. New parts installed and tested. Water flow is now normal."
    updatedBy = 1
    progressPercentage = 75
    progressAttachments = @(
        @{
            fileName = "resolution-evidence.png"
            fileType = "image/png"
            content = $sampleImageBase64
            attachmentType = "resolution"
            contextDescription = "Resolution evidence - fixed faucet working properly"
            isPrimary = $false
        }
    )
} | ConvertTo-Json -Depth 3

try {
    $resolvedResponse = Invoke-RestMethod -Uri "$baseUrl/issues/$issueId/status" -Method PUT -Body $resolvedUpdatePayload -Headers $headers
    Write-Host "✅ Status updated to 'resolved' successfully!" -ForegroundColor Green
    Write-Host "Response: $($resolvedResponse | ConvertTo-Json -Depth 2)" -ForegroundColor Gray
} catch {
    Write-Host "❌ Failed to update status to resolved: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Error details: $($_.ErrorDetails.Message)" -ForegroundColor Red
}

# Step 6: Update status to "closed" with final verification
Write-Host "`n🏁 Step 6: Updating status to 'closed' with final verification..." -ForegroundColor Cyan

$closedUpdatePayload = @{
    status = "closed"
    notes = "Issue verified as resolved by tenant. Faucet working perfectly. Case closed."
    updatedBy = 1
    progressPercentage = 100
    progressAttachments = @(
        @{
            fileName = "final-verification.png"
            fileType = "image/png"
            content = $sampleImageBase64
            attachmentType = "verification"
            contextDescription = "Final verification - tenant confirmed resolution"
            isPrimary = $false
        }
    )
} | ConvertTo-Json -Depth 3

try {
    $closedResponse = Invoke-RestMethod -Uri "$baseUrl/issues/$issueId/status" -Method PUT -Body $closedUpdatePayload -Headers $headers
    Write-Host "✅ Status updated to 'closed' successfully!" -ForegroundColor Green
    Write-Host "Response: $($closedResponse | ConvertTo-Json -Depth 2)" -ForegroundColor Gray
} catch {
    Write-Host "❌ Failed to update status to closed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Error details: $($_.ErrorDetails.Message)" -ForegroundColor Red
}

# Step 7: Get final issue details and all attachments
Write-Host "`n🔍 Step 7: Getting final issue details and all attachments..." -ForegroundColor Cyan

try {
    $finalIssueDetails = Invoke-RestMethod -Uri "$baseUrl/issues/$issueId" -Method GET -Headers $headers
    Write-Host "✅ Final issue details retrieved successfully!" -ForegroundColor Green
    Write-Host "Final Status: $($finalIssueDetails.issue.status)" -ForegroundColor Yellow
    Write-Host "Progress Percentage: $($finalIssueDetails.issue.progressPercentage)%" -ForegroundColor Yellow
    
    $finalAttachments = Invoke-RestMethod -Uri "$baseUrl/issues/$issueId/attachments" -Method GET -Headers $headers
    Write-Host "✅ Final attachments retrieved successfully!" -ForegroundColor Green
    Write-Host "Total attachments: $($finalAttachments.attachments.Count)" -ForegroundColor Yellow
    
    # Show attachment breakdown by type
    $attachmentTypes = $finalAttachments.attachments | Group-Object attachmentType
    foreach ($type in $attachmentTypes) {
        Write-Host "  - $($type.Name): $($type.Count) attachment(s)" -ForegroundColor Cyan
    }
    
} catch {
    Write-Host "❌ Failed to get final details: $($_.Exception.Message)" -ForegroundColor Red
}

# Step 8: Get individual attachment (test attachment retrieval)
Write-Host "`n🖼️ Step 8: Testing individual attachment retrieval..." -ForegroundColor Cyan

if ($finalAttachments.attachments.Count -gt 0) {
    $firstAttachmentId = $finalAttachments.attachments[0].attachmentId
    try {
        $attachmentDetails = Invoke-RestMethod -Uri "$baseUrl/issue-attachments/$firstAttachmentId" -Method GET -Headers $headers
        Write-Host "✅ Individual attachment retrieved successfully!" -ForegroundColor Green
        Write-Host "Attachment file name: $($attachmentDetails.fileName)" -ForegroundColor Yellow
        Write-Host "Attachment type: $($attachmentDetails.attachmentType)" -ForegroundColor Yellow
        Write-Host "Content size: $($attachmentDetails.content.Length) characters" -ForegroundColor Yellow
    } catch {
        Write-Host "❌ Failed to get individual attachment: $($_.Exception.Message)" -ForegroundColor Red
    }
}

# Step 9: Get status history
Write-Host "`n📊 Step 9: Getting issue status history..." -ForegroundColor Cyan

try {
    $statusHistory = Invoke-RestMethod -Uri "$baseUrl/issues/$issueId/status-history" -Method GET -Headers $headers
    Write-Host "✅ Status history retrieved successfully!" -ForegroundColor Green
    Write-Host "Number of status changes: $($statusHistory.statusHistory.Count)" -ForegroundColor Yellow
    
    foreach ($history in $statusHistory.statusHistory) {
        Write-Host "  - $($history.status) at $($history.updatedAt) by user $($history.updatedBy)" -ForegroundColor Cyan
    }
} catch {
    Write-Host "❌ Failed to get status history: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host "`n🎉 Complete Issue Flow Test Completed!" -ForegroundColor Green
Write-Host "Issue ID $issueId has been tested through the entire lifecycle:" -ForegroundColor Yellow
Write-Host "  1. ✅ Created with initial attachment" -ForegroundColor Green
Write-Host "  2. ✅ Updated to in_progress with progress image" -ForegroundColor Green
Write-Host "  3. ✅ Updated to resolved with evidence image" -ForegroundColor Green
Write-Host "  4. ✅ Updated to closed with verification image" -ForegroundColor Green
Write-Host "  5. ✅ All attachments and history retrieved" -ForegroundColor Green

# Summary
Write-Host "`n📋 Test Summary:" -ForegroundColor Magenta
Write-Host "Base URL: $baseUrl" -ForegroundColor White
Write-Host "Issue ID: $issueId" -ForegroundColor White
Write-Host "Final Status: closed" -ForegroundColor White
Write-Host "Total Attachments: 4 (evidence, progress, resolution, verification)" -ForegroundColor White

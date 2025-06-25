# PowerShell script to test issue attachments API
$baseUrl = "http://localhost:8001/v1"

Write-Host "Testing Issue Attachments API..." -ForegroundColor Green

# First, let's login and get a token
$loginData = @{
    email = "ayub@gmail.com"
    password = "123456"
} | ConvertTo-Json

Write-Host "Logging in..." -ForegroundColor Yellow
try {
    $loginResponse = Invoke-RestMethod -Uri "$baseUrl/auth/login" -Method POST -Body $loginData -ContentType "application/json"
    $token = $loginResponse.token
    Write-Host "Login successful. Token: $($token.Substring(0,20))..." -ForegroundColor Green
} catch {
    Write-Host "Login failed: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

$headers = @{
    "Authorization" = "Bearer $token"
    "Content-Type" = "application/json"
}

# Test: Get issue details for issue ID 8
Write-Host "`nTesting issue details API for issue ID 8..." -ForegroundColor Yellow
try {
    $issueResponse = Invoke-RestMethod -Uri "$baseUrl/issues/8" -Method GET -Headers $headers
    Write-Host "Issue details retrieved successfully:" -ForegroundColor Green
    Write-Host "Issue ID: $($issueResponse.issue.issue_id)" -ForegroundColor Cyan
    Write-Host "Status: $($issueResponse.issue.status)" -ForegroundColor Cyan
    Write-Host "Has Image Attachment: $($issueResponse.issue.has_image_attachment)" -ForegroundColor Cyan
    Write-Host "Description: $($issueResponse.issue.description)" -ForegroundColor Cyan
} catch {
    Write-Host "Failed to get issue details: $($_.Exception.Message)" -ForegroundColor Red
}

# Test: Get attachments for issue ID 8
Write-Host "`nTesting attachments API for issue ID 8..." -ForegroundColor Yellow
try {
    $attachmentsResponse = Invoke-RestMethod -Uri "$baseUrl/issues/8/attachments" -Method GET -Headers $headers
    Write-Host "Attachments retrieved successfully:" -ForegroundColor Green
    
    if ($attachmentsResponse.attachments -and $attachmentsResponse.attachments.Count -gt 0) {
        Write-Host "Number of attachments: $($attachmentsResponse.attachments.Count)" -ForegroundColor Cyan
        
        foreach ($attachment in $attachmentsResponse.attachments) {
            Write-Host "- Attachment ID: $($attachment.attachmentId)" -ForegroundColor White
            Write-Host "  Filename: $($attachment.fileName)" -ForegroundColor White
            Write-Host "  File Type: $($attachment.fileType)" -ForegroundColor White
            Write-Host "  Attachment Type: $($attachment.attachmentType)" -ForegroundColor White
            Write-Host "  Is Primary: $($attachment.isPrimary)" -ForegroundColor White
            Write-Host "  Uploaded At: $($attachment.uploadedAt)" -ForegroundColor White
            Write-Host "" 
        }
    } else {
        Write-Host "No attachments found" -ForegroundColor Yellow
    }
} catch {
    Write-Host "Failed to get attachments: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Status Code: $($_.Exception.Response.StatusCode)" -ForegroundColor Red
}

# Test: Get all issues to see the attachment count
Write-Host "`nTesting issues list API..." -ForegroundColor Yellow
try {
    $issuesResponse = Invoke-RestMethod -Uri "$baseUrl/issues" -Method GET -Headers $headers
    Write-Host "Issues list retrieved successfully:" -ForegroundColor Green
    
    if ($issuesResponse.issues -and $issuesResponse.issues.Count -gt 0) {
        Write-Host "Number of issues: $($issuesResponse.issues.Count)" -ForegroundColor Cyan
        
        foreach ($issue in $issuesResponse.issues) {
            Write-Host "- Issue ID: $($issue.issue_id) | Status: $($issue.status) | Has Image: $($issue.has_image_attachment)" -ForegroundColor White
        }
    } else {
        Write-Host "No issues found" -ForegroundColor Yellow
    }
} catch {
    Write-Host "Failed to get issues list: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host "`nTest completed!" -ForegroundColor Green

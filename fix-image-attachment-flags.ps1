# PowerShell script to fix has_image_attachment flags using direct SQL
$baseUrl = "http://localhost:8001/v1"

Write-Host "Fixing has_image_attachment flags for all issues..." -ForegroundColor Green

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

# Check current state of issue 8
Write-Host "`nChecking current state of issue 8..." -ForegroundColor Yellow
try {
    $issueResponse = Invoke-RestMethod -Uri "$baseUrl/issues/8" -Method GET -Headers $headers
    Write-Host "Issue 8 - Has Image Attachment: $($issueResponse.issue.has_image_attachment)" -ForegroundColor Cyan
} catch {
    Write-Host "Failed to get issue details: $($_.Exception.Message)" -ForegroundColor Red
}

# Since we don't have a direct SQL execution endpoint, let's use a workaround:
# We'll need to rebuild the application to pick up the changes and then restart the server

Write-Host "`nTo fix the database, please:" -ForegroundColor Yellow
Write-Host "1. Rebuild the Go application to pick up the entity changes" -ForegroundColor White
Write-Host "2. Or run this SQL query directly in your database:" -ForegroundColor White
Write-Host "" 
Write-Host "UPDATE issues" -ForegroundColor Green
Write-Host "SET has_image_attachment = (" -ForegroundColor Green
Write-Host "    SELECT CASE" -ForegroundColor Green
Write-Host "        WHEN COUNT(*) > 0 THEN true" -ForegroundColor Green
Write-Host "        ELSE false" -ForegroundColor Green
Write-Host "    END" -ForegroundColor Green
Write-Host "    FROM issue_attachments" -ForegroundColor Green
Write-Host "    WHERE issue_attachments.issue_id = issues.issue_id" -ForegroundColor Green
Write-Host "    AND (issue_attachments.is_deleted = false OR issue_attachments.is_deleted IS NULL)" -ForegroundColor Green
Write-Host ");" -ForegroundColor Green

Write-Host "`nScript completed!" -ForegroundColor Green

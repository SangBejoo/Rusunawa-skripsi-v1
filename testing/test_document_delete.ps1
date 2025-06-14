# Test script to debug document deletion
Write-Host "=== Document Delete API Test ===" -ForegroundColor Green

# Test parameters - Replace with actual values
$documentId = 1  # Replace with actual document ID to test
$tenantId = 1    # Replace with actual tenant ID
$token = "your-jwt-token-here"  # Replace with actual JWT token

Write-Host "Testing DELETE /v1/documents/$documentId with tenantId=$tenantId" -ForegroundColor Yellow

# Test the API endpoint
$url = "http://localhost:8001/v1/documents/$documentId"
$headers = @{
    "Authorization" = "Bearer $token"
    "Content-Type" = "application/json"
}

try {
    Write-Host "Making DELETE request to: $url" -ForegroundColor Cyan
    Write-Host "With tenantId query parameter: $tenantId" -ForegroundColor Cyan
    
    # Make the DELETE request with tenantId as query parameter
    $response = Invoke-RestMethod -Uri "$url?tenantId=$tenantId" -Method DELETE -Headers $headers
    
    Write-Host "✅ Delete successful!" -ForegroundColor Green
    Write-Host "Response: $($response | ConvertTo-Json -Depth 3)" -ForegroundColor Green
} catch {
    Write-Host "❌ Delete failed!" -ForegroundColor Red
    Write-Host "Error: $($_.Exception.Message)" -ForegroundColor Red
    
    if ($_.Exception.Response) {
        $statusCode = $_.Exception.Response.StatusCode.value__
        Write-Host "Status Code: $statusCode" -ForegroundColor Red
        
        # Try to get the response body
        try {
            $reader = New-Object System.IO.StreamReader($_.Exception.Response.GetResponseStream())
            $responseBody = $reader.ReadToEnd()
            Write-Host "Response Body: $responseBody" -ForegroundColor Red
        } catch {
            Write-Host "Could not read response body" -ForegroundColor Red
        }
    }
}

Write-Host "`n=== Instructions ===" -ForegroundColor Yellow
Write-Host "1. Replace the documentId, tenantId, and token variables with real values"
Write-Host "2. Make sure the backend server is running on localhost:8001"
Write-Host "3. Check if the document exists and belongs to the specified tenant"
Write-Host "4. Verify the backend implementation handles the tenantId query parameter correctly"

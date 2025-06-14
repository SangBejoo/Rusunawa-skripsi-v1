# Test payment proof storage functionality
Write-Host "Testing Payment Proof Storage Functionality" -ForegroundColor Yellow
Write-Host "============================================" -ForegroundColor Yellow

# Check if storage directory exists
$storageDir = "d:\journal skripsi\rusunawa\Rusunawa-skripsi-v1\storage\payment_proofs"
if (Test-Path $storageDir) {
    Write-Host "✅ Storage directory exists: $storageDir" -ForegroundColor Green
    
    # List existing files
    $files = Get-ChildItem $storageDir -ErrorAction SilentlyContinue
    if ($files) {
        Write-Host "📁 Existing files in storage:" -ForegroundColor Cyan
        $files | ForEach-Object {
            Write-Host "  - $($_.Name) ($($_.Length) bytes)" -ForegroundColor Gray
        }
    } else {
        Write-Host "📁 Storage directory is empty" -ForegroundColor Yellow
    }
} else {
    Write-Host "❌ Storage directory does not exist: $storageDir" -ForegroundColor Red
    Write-Host "Creating storage directory..." -ForegroundColor Cyan
    New-Item -ItemType Directory -Path $storageDir -Force | Out-Null
    Write-Host "✅ Storage directory created" -ForegroundColor Green
}

Write-Host "`n" -ForegroundColor Yellow
Write-Host "Testing Database Storage Fields:" -ForegroundColor Yellow
Write-Host "================================" -ForegroundColor Yellow

# Test database fields for payment proofs
Write-Host "Checking payment_proofs table structure..." -ForegroundColor Cyan

try {
    $dockerRunning = docker ps --format "table {{.Names}}" | Select-String "deployment-db-1"
    if ($dockerRunning) {
        $dbStructure = docker exec -it deployment-db-1 psql -U postgres -d postgres -c "\d payment_proofs" 2>$null
        if ($dbStructure) {
            Write-Host "✅ payment_proofs table structure:" -ForegroundColor Green
            Write-Host $dbStructure -ForegroundColor Gray
        } else {
            Write-Host "❌ Could not retrieve payment_proofs table structure" -ForegroundColor Red
        }
    } else {
        Write-Host "⏳ Database container not running yet" -ForegroundColor Yellow
    }
} catch {
    Write-Host "⏳ Database not accessible yet: $($_.Exception.Message)" -ForegroundColor Yellow
}

Write-Host "`n" -ForegroundColor Yellow
Write-Host "Testing Base64 Encoding Function:" -ForegroundColor Yellow
Write-Host "==================================" -ForegroundColor Yellow

# Create a simple test image (1x1 pixel PNG)
$testImageBytes = @(
    0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, # PNG signature
    0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52, # IHDR chunk
    0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, # 1x1 image
    0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
    0xDE, 0x00, 0x00, 0x00, 0x0C, 0x49, 0x44, 0x41,
    0x54, 0x08, 0x99, 0x01, 0x01, 0x00, 0x00, 0x00,
    0xFF, 0xFF, 0x00, 0x00, 0x00, 0x02, 0x00, 0x01,
    0xE5, 0x27, 0xDE, 0xFC, 0x00, 0x00, 0x00, 0x00,
    0x49, 0x45, 0x4E, 0x44, 0xAE, 0x42, 0x60, 0x82  # IEND chunk
)

# Convert to base64
$base64Image = [System.Convert]::ToBase64String($testImageBytes)
Write-Host "✅ Test image created and encoded to base64" -ForegroundColor Green
Write-Host "Base64 length: $($base64Image.Length) characters" -ForegroundColor Gray

# Prepare test data for manual payment with image
$testPaymentData = @{
    "booking_id" = 1
    "tenant_id" = 1
    "amount" = 500000
    "payment_proof_base64" = $base64Image
    "bank_name" = "Test Bank"
    "account_holder_name" = "Test User"
    "transfer_date" = (Get-Date -Format "yyyy-MM-ddTHH:mm:ssZ")
    "notes" = "Test payment proof upload"
} | ConvertTo-Json

Write-Host "`nTest payment data prepared with image:" -ForegroundColor Cyan
Write-Host "- Bank: Test Bank" -ForegroundColor Gray
Write-Host "- Amount: 500000" -ForegroundColor Gray
Write-Host "- Image size: $($testImageBytes.Length) bytes" -ForegroundColor Gray

Write-Host "`n" -ForegroundColor Yellow
Write-Host "Frontend Integration Test:" -ForegroundColor Yellow
Write-Host "==========================" -ForegroundColor Yellow

# Check if frontend is accessible
try {
    $frontendResponse = Invoke-WebRequest -Uri "http://localhost:3000" -UseBasicParsing -TimeoutSec 5
    Write-Host "✅ Frontend is accessible (Status: $($frontendResponse.StatusCode))" -ForegroundColor Green
} catch {
    Write-Host "❌ Frontend not accessible: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host "`n" -ForegroundColor Yellow
Write-Host "====================" -ForegroundColor Yellow
Write-Host "STORAGE TEST COMPLETE" -ForegroundColor Yellow
Write-Host "====================" -ForegroundColor Yellow

Write-Host "`nNext Steps:" -ForegroundColor Cyan
Write-Host "1. Wait for backend rebuild to complete" -ForegroundColor Gray
Write-Host "2. Test manual payment creation with image upload" -ForegroundColor Gray
Write-Host "3. Verify image is stored in database and/or filesystem" -ForegroundColor Gray
Write-Host "4. Test admin verification workflow" -ForegroundColor Gray

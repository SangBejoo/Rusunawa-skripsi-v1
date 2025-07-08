# Fix Midtrans Payment NULL Verification Fields
# This script fixes the NULL verification data in your payments table

Write-Host "🔧 FIXING MIDTRANS PAYMENT NULL VERIFICATION FIELDS" -ForegroundColor Cyan
Write-Host "=================================================" -ForegroundColor Cyan

# Database connection parameters
$env:PGPASSWORD = "postgres"
$dbHost = "localhost"
$dbPort = "5432"
$dbName = "rusunawa"
$dbUser = "postgres"

# Check if psql is available
if (!(Get-Command psql -ErrorAction SilentlyContinue)) {
    Write-Host "❌ ERROR: psql command not found. Please install PostgreSQL client tools." -ForegroundColor Red
    exit 1
}

Write-Host "📊 Current payment data BEFORE fix:" -ForegroundColor Yellow
psql -h $dbHost -p $dbPort -U $dbUser -d $dbName -c "
SELECT 
    payment_id,
    status,
    payment_method,
    verified_at IS NULL as verified_at_null,
    verified_by,
    verified_by_user_id IS NULL as verified_by_user_id_null,
    verified_by_role IS NULL as verified_by_role_null,
    verification_notes IS NULL as verification_notes_null,
    payment_url IS NULL as payment_url_null
FROM payments 
WHERE payment_method = 'midtrans' 
ORDER BY payment_id;
"

Write-Host "`n🔧 Applying fixes..." -ForegroundColor Green

# Execute the fix script
$fixScript = "d:\journal skripsi\rusunawa\Rusunawa-skripsi-v1\migration\db\script\FIX_MIDTRANS_VERIFICATION_NULLS.sql"

if (Test-Path $fixScript) {
    psql -h $dbHost -p $dbPort -U $dbUser -d $dbName -f $fixScript
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✅ Fix applied successfully!" -ForegroundColor Green
    } else {
        Write-Host "❌ Error applying fix. Check the output above." -ForegroundColor Red
        exit 1
    }
} else {
    Write-Host "❌ ERROR: Fix script not found at $fixScript" -ForegroundColor Red
    exit 1
}

Write-Host "`n📊 Payment data AFTER fix:" -ForegroundColor Yellow
psql -h $dbHost -p $dbPort -U $dbUser -d $dbName -c "
SELECT 
    payment_id,
    status,
    payment_method,
    verified_at IS NULL as verified_at_null,
    verified_by,
    verified_by_user_id IS NULL as verified_by_user_id_null,
    verified_by_role,
    LEFT(verification_notes, 50) as verification_notes_preview,
    payment_url IS NOT NULL as has_payment_url
FROM payments 
WHERE payment_method = 'midtrans' 
ORDER BY payment_id;
"

Write-Host "`n✨ SUMMARY:" -ForegroundColor Cyan
Write-Host "- Fixed NULL verification fields for Midtrans payments" -ForegroundColor Green  
Write-Host "- Set verified_by = 1 (system user)" -ForegroundColor Green
Write-Host "- Set verified_by_user_id = 1 (for audit trail)" -ForegroundColor Green
Write-Host "- Set verified_by_role = 'midtrans'" -ForegroundColor Green
Write-Host "- Set verification_notes with auto-verify message" -ForegroundColor Green
Write-Host "- Updated payment_url with Midtrans dashboard links" -ForegroundColor Green

Write-Host "`n🎯 The NULL fields issue should now be resolved!" -ForegroundColor Green
Write-Host "Restart your application to test the changes." -ForegroundColor Yellow

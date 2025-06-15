# Apply database migration for payment_proofs table fix
Write-Host "=== APPLYING PAYMENT PROOFS TABLE MIGRATION ===" -ForegroundColor Green

# Check if Docker is running and database container exists
$containerExists = docker ps -q -f name=deployment_db_1
if (-not $containerExists) {
    $containerExists = docker ps -q -f name=deployment-db-1
}
if (-not $containerExists) {
    $containerExists = docker ps -q -f name=rusunawa-skripsi-v1_db_1
}

if (-not $containerExists) {
    Write-Error "Database container not found. Please start docker-compose first:"
    Write-Host "cd deployment && docker-compose up -d" -ForegroundColor Yellow
    exit 1
}

Write-Host "Found database container: $containerExists" -ForegroundColor Green

# Apply the migration script
Write-Host "Applying migration script..." -ForegroundColor Yellow
$migrationResult = docker exec -i $containerExists psql -U postgres -d postgres -f /dev/stdin < migration_fix_payment_proofs.sql 2>&1

if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Migration applied successfully!" -ForegroundColor Green
    Write-Host "Migration output:" -ForegroundColor Gray
    Write-Host $migrationResult
} else {
    Write-Host "❌ Migration failed:" -ForegroundColor Red
    Write-Host $migrationResult
    exit 1
}

# Verify the changes
Write-Host "`nVerifying table structure..." -ForegroundColor Yellow
$verifyQuery = @"
SELECT column_name, data_type, is_nullable, column_default 
FROM information_schema.columns 
WHERE table_name = 'payment_proofs' 
ORDER BY ordinal_position;
"@

$verifyResult = docker exec -i $containerExists psql -U postgres -d postgres -c "$verifyQuery"
Write-Host "Current payment_proofs table structure:" -ForegroundColor Cyan
Write-Host $verifyResult

Write-Host "`n✅ Database migration completed successfully!" -ForegroundColor Green
Write-Host "The payment_proofs table now supports database-only image storage." -ForegroundColor Green

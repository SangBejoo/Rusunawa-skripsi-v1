# Apply seed data for analytics and forecasting
Write-Host "=== APPLYING SEED DATA FOR ANALYTICS ===" -ForegroundColor Green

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

# Check if seed file exists
$seedFile = "migration\db\seed\example_seed.sql"
if (-not (Test-Path $seedFile)) {
    Write-Error "Seed file not found: $seedFile"
    exit 1
}

Write-Host "Found seed file: $seedFile" -ForegroundColor Green

# Apply the seed data
Write-Host "Applying seed data for historical analytics..." -ForegroundColor Yellow
$seedResult = Get-Content $seedFile | docker exec -i $containerExists psql -U postgres -d rusunawa_dev

if ($LASTEXITCODE -eq 0) {
    Write-Host "✅ Seed data applied successfully!" -ForegroundColor Green
    Write-Host "You should now have 6 months of historical payment data for forecasting." -ForegroundColor Green
} else {
    Write-Host "❌ Seed data application failed:" -ForegroundColor Red
    Write-Host $seedResult -ForegroundColor Red
    
    # Try with different database names
    Write-Host "Trying with postgres database..." -ForegroundColor Yellow
    $seedResult2 = Get-Content $seedFile | docker exec -i $containerExists psql -U postgres -d postgres
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✅ Seed data applied successfully to postgres database!" -ForegroundColor Green
    } else {
        Write-Host "❌ Still failed. Error details:" -ForegroundColor Red
        Write-Host $seedResult2 -ForegroundColor Red
    }
}

Write-Host ""
Write-Host "Seed data includes:" -ForegroundColor Cyan
Write-Host "- 10 tenants" -ForegroundColor White
Write-Host "- 14 rooms with different types" -ForegroundColor White  
Write-Host "- 32 bookings spanning 6 months" -ForegroundColor White
Write-Host "- 32 payments with historical data" -ForegroundColor White
Write-Host "- Various room amenities and rates" -ForegroundColor White
Write-Host ""
Write-Host "This should provide sufficient data for revenue forecasting!" -ForegroundColor Green

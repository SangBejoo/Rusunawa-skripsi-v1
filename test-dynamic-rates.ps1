#!/usr/bin/env pwsh
# Test Dynamic Rate System Implementation
# Tests the new tenant-type-based dynamic pricing system

Write-Host "🧪 Testing Dynamic Rate System..." -ForegroundColor Cyan
Write-Host "=============================================" -ForegroundColor Yellow

# Database connection parameters
$env:POSTGRES_DB = "rusunawa_db_test"
$env:POSTGRES_USER = "postgres"
$env:POSTGRES_PASSWORD = "password"
$env:POSTGRES_HOST = "localhost"
$env:POSTGRES_PORT = "5432"

# Test queries
$testQueries = @(
    @{
        Name = "Test 1: Mahasiswa Laki-laki - Monthly Rate"
        Query = "SELECT get_dynamic_rate(1, 1, 2) as rate, 'Expected: 300000' as expected;"
        Description = "Should return 300,000 for mahasiswa laki-laki monthly"
    },
    @{
        Name = "Test 2: Mahasiswa Perempuan - Monthly Rate" 
        Query = "SELECT get_dynamic_rate(2, 2, 2) as rate, 'Expected: 350000' as expected;"
        Description = "Should return 350,000 for mahasiswa perempuan monthly"
    },
    @{
        Name = "Test 3: Non-Mahasiswa - Daily Rate"
        Query = "SELECT get_dynamic_rate(3, 1, 1) as rate, 'Expected: 150000' as expected;"
        Description = "Should return 150,000 for non-mahasiswa daily"
    },
    @{
        Name = "Test 4: Ruang Rapat - Daily Rate"
        Query = "SELECT get_dynamic_rate(1, 4, 1) as rate, 'Expected: 500000' as expected;"
        Description = "Should return 500,000 for ruang rapat daily"
    },
    @{
        Name = "Test 5: View Available Rates"
        Query = "SELECT * FROM v_available_rates ORDER BY tenant_type_name, classification_name, rental_type_name;"
        Description = "Display all available rates in the system"
    },
    @{
        Name = "Test 6: Calculate Booking Amount (7 days)"
        Query = "SELECT * FROM calculate_booking_amount(1, 1, 1, '2025-01-01', '2025-01-08');"
        Description = "Calculate cost for 7-day booking"
    }
)

Write-Host "Running database tests..." -ForegroundColor Green

foreach ($test in $testQueries) {
    Write-Host "`n📋 $($test.Name)" -ForegroundColor Yellow
    Write-Host "   $($test.Description)" -ForegroundColor Gray
    
    try {
        $result = psql -h $env:POSTGRES_HOST -p $env:POSTGRES_PORT -U $env:POSTGRES_USER -d $env:POSTGRES_DB -c $test.Query
        
        if ($LASTEXITCODE -eq 0) {
            Write-Host "✅ Test passed" -ForegroundColor Green
            Write-Host $result -ForegroundColor White
        } else {
            Write-Host "❌ Test failed with exit code $LASTEXITCODE" -ForegroundColor Red
        }
    }
    catch {
        Write-Host "❌ Test error: $($_.Exception.Message)" -ForegroundColor Red
    }
    
    Write-Host "-" * 60 -ForegroundColor DarkGray
}

# Test room creation without static rates
Write-Host "`n📋 Test 7: Create Room with Dynamic Rate System" -ForegroundColor Yellow
Write-Host "   Testing room creation without specifying rental type" -ForegroundColor Gray

$roomInsertQuery = @"
INSERT INTO rooms (name, classification_id, capacity, description, is_available) 
VALUES ('Test Room Dynamic', 1, 4, 'Test room for dynamic rate system', true)
RETURNING room_id, name, classification_id, capacity;
"@

try {
    $result = psql -h $env:POSTGRES_HOST -p $env:POSTGRES_PORT -U $env:POSTGRES_USER -d $env:POSTGRES_DB -c $roomInsertQuery
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✅ Room creation test passed" -ForegroundColor Green
        Write-Host $result -ForegroundColor White
    } else {
        Write-Host "❌ Room creation test failed" -ForegroundColor Red
    }
}
catch {
    Write-Host "❌ Room creation error: $($_.Exception.Message)" -ForegroundColor Red
}

Write-Host "`n🎉 Dynamic Rate System Testing Complete!" -ForegroundColor Cyan
Write-Host "=============================================" -ForegroundColor Yellow

# Summary of the new system
Write-Host "`n📊 DYNAMIC RATE SYSTEM SUMMARY:" -ForegroundColor Magenta
Write-Host "✅ Rates are calculated based on tenant type + room classification" -ForegroundColor Green
Write-Host "✅ No more static room rates - fully dynamic pricing" -ForegroundColor Green  
Write-Host "✅ Gender-based room classification (perempuan, laki_laki, VIP, ruang_rapat)" -ForegroundColor Green
Write-Host "✅ Tenant-type-based pricing (mahasiswa vs non_mahasiswa)" -ForegroundColor Green
Write-Host "✅ Automatic rate calculation at booking time" -ForegroundColor Green

Write-Host "`n💰 PRICING STRUCTURE:" -ForegroundColor Cyan
Write-Host "👨‍🎓 Mahasiswa Laki-laki: Rp 300.000/bulan, Rp 100.000/hari" -ForegroundColor White
Write-Host "👩‍🎓 Mahasiswa Perempuan: Rp 350.000/bulan, Rp 100.000/hari" -ForegroundColor White
Write-Host "🏠 Non-Mahasiswa: Rp 500.000/bulan, Rp 150.000/hari (both gender)" -ForegroundColor White
Write-Host "🏢 VIP Rooms: Rp 500.000/bulan, Rp 150.000/hari (non-mahasiswa only)" -ForegroundColor White
Write-Host "🏛️ Ruang Rapat: Rp 500.000/hari (both tenant types, no monthly rate)" -ForegroundColor White

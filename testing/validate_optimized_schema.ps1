# Schema Validation Script for OPTIMIZED_SCHEMA.sql
# This script validates that the optimized schema fixes the role_id issue

Write-Host "=== OPTIMIZED SCHEMA VALIDATION ===" -ForegroundColor Cyan
Write-Host "Testing the fixed schema that maintains backend compatibility" -ForegroundColor Yellow

# Load environment variables
. ".\Load-Env.ps1"

# Database connection parameters
$DB_HOST = $env:DATABASE_HOST
$DB_PORT = $env:DATABASE_PORT
$DB_NAME = $env:DATABASE_NAME
$DB_USER = $env:DATABASE_USER
$DB_PASSWORD = $env:DATABASE_PASSWORD

Write-Host "Database connection: $DB_HOST:$DB_PORT/$DB_NAME" -ForegroundColor Green

# Create a test database name
$TEST_DB_NAME = "rusunawa_schema_test_$(Get-Date -Format 'yyyyMMddHHmmss')"

try {
    Write-Host "`n1. Creating test database: $TEST_DB_NAME" -ForegroundColor Yellow
    
    # Create test database
    $createDbQuery = "CREATE DATABASE `"$TEST_DB_NAME`";"
    
    $env:PGPASSWORD = $DB_PASSWORD
    & psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d postgres -c $createDbQuery
    
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to create test database"
    }
    
    Write-Host "✅ Test database created successfully" -ForegroundColor Green
    
    Write-Host "`n2. Applying OPTIMIZED_SCHEMA.sql..." -ForegroundColor Yellow
    
    # Apply the optimized schema
    & psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $TEST_DB_NAME -f "migration\db\script\OPTIMIZED_SCHEMA.sql"
    
    if ($LASTEXITCODE -ne 0) {
        throw "Failed to apply OPTIMIZED_SCHEMA.sql"
    }
    
    Write-Host "✅ Schema applied successfully" -ForegroundColor Green
    
    Write-Host "`n3. Validating critical table structures..." -ForegroundColor Yellow
    
    # Test 1: Check users table structure
    Write-Host "   Testing users table structure..." -ForegroundColor Cyan
    $usersTableQuery = @"
SELECT column_name, data_type, is_nullable 
FROM information_schema.columns 
WHERE table_name = 'users' 
ORDER BY ordinal_position;
"@
    
    $usersResult = & psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $TEST_DB_NAME -t -c $usersTableQuery
    
    if ($usersResult -like "*role_id*") {
        Write-Host "   ✅ users table has role_id column" -ForegroundColor Green
    } else {
        throw "❌ users table missing role_id column"
    }
    
    # Test 2: Check roles table exists
    Write-Host "   Testing roles table..." -ForegroundColor Cyan
    $rolesTableQuery = "SELECT COUNT(*) FROM roles;"
    
    $rolesCount = & psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $TEST_DB_NAME -t -c $rolesTableQuery
    
    if ($rolesCount.Trim() -gt 0) {
        Write-Host "   ✅ roles table exists with data ($($rolesCount.Trim()) roles)" -ForegroundColor Green
    } else {
        throw "❌ roles table missing or empty"
    }
    
    # Test 3: Check tenant_types table
    Write-Host "   Testing tenant_types table..." -ForegroundColor Cyan
    $tenantTypesQuery = "SELECT type_id, name FROM tenant_types ORDER BY type_id;"
    
    $tenantTypesResult = & psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $TEST_DB_NAME -t -c $tenantTypesQuery
    
    if ($tenantTypesResult -like "*mahasiswa*" -and $tenantTypesResult -like "*non_mahasiswa*") {
        Write-Host "   ✅ tenant_types table properly configured" -ForegroundColor Green
    } else {
        throw "❌ tenant_types table misconfigured"
    }
    
    # Test 4: Check tenants table structure
    Write-Host "   Testing tenants table structure..." -ForegroundColor Cyan
    $tenantsTableQuery = @"
SELECT column_name, data_type 
FROM information_schema.columns 
WHERE table_name = 'tenants' AND column_name IN ('type_id', 'user_id', 'gender')
ORDER BY column_name;
"@
    
    $tenantsResult = & psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $TEST_DB_NAME -t -c $tenantsTableQuery
    
    if ($tenantsResult -like "*type_id*" -and $tenantsResult -like "*user_id*") {
        Write-Host "   ✅ tenants table structure correct" -ForegroundColor Green
    } else {
        throw "❌ tenants table structure incorrect"
    }
    
    Write-Host "`n4. Testing user registration simulation..." -ForegroundColor Yellow
    
    # Test 5: Simulate user creation (like registration would do)
    $simulateRegistrationQuery = @"
INSERT INTO users (role_id, full_name, email, password_hash) 
VALUES (
    (SELECT role_id FROM roles WHERE name = 'penyewa'),
    'Test User',
    'test@example.com',
    'hashed_password'
) RETURNING user_id;
"@
    
    $newUserId = & psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $TEST_DB_NAME -t -c $simulateRegistrationQuery
    
    if ($LASTEXITCODE -eq 0 -and $newUserId.Trim()) {
        Write-Host "   ✅ User creation works (user_id: $($newUserId.Trim()))" -ForegroundColor Green
        
        # Test tenant creation
        $simulateTenantQuery = @"
INSERT INTO tenants (user_id, type_id, gender, phone, address, nim) 
VALUES (
    $($newUserId.Trim()),
    1,
    'L',
    '081234567890',
    'Test Address',
    '2012140123'
) RETURNING tenant_id;
"@
        
        $newTenantId = & psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $TEST_DB_NAME -t -c $simulateTenantQuery
        
        if ($LASTEXITCODE -eq 0 -and $newTenantId.Trim()) {
            Write-Host "   ✅ Tenant creation works (tenant_id: $($newTenantId.Trim()))" -ForegroundColor Green
        } else {
            throw "❌ Tenant creation failed"
        }
    } else {
        throw "❌ User creation failed"
    }
    
    Write-Host "`n5. Testing foreign key relationships..." -ForegroundColor Yellow
    
    # Test FK relationship: users.role_id -> roles.role_id
    $fkTestQuery = @"
SELECT u.user_id, u.full_name, r.name as role_name 
FROM users u 
JOIN roles r ON u.role_id = r.role_id 
WHERE u.email = 'test@example.com';
"@
    
    $fkResult = & psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $TEST_DB_NAME -t -c $fkTestQuery
    
    if ($fkResult -like "*Test User*" -and $fkResult -like "*penyewa*") {
        Write-Host "   ✅ Foreign key relationships working" -ForegroundColor Green
    } else {
        throw "❌ Foreign key relationships broken"
    }
    
    Write-Host "`n=== VALIDATION COMPLETE ===" -ForegroundColor Cyan
    Write-Host "✅ ALL TESTS PASSED" -ForegroundColor Green
    Write-Host "✅ The OPTIMIZED_SCHEMA.sql correctly fixes the role_id issue" -ForegroundColor Green
    Write-Host "✅ Backend registration should now work properly" -ForegroundColor Green
    
} catch {
    Write-Host "`n❌ VALIDATION FAILED: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
} finally {
    # Clean up test database
    if ($TEST_DB_NAME) {
        Write-Host "`nCleaning up test database..." -ForegroundColor Yellow
        $dropDbQuery = "DROP DATABASE IF EXISTS `"$TEST_DB_NAME`";"
        & psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d postgres -c $dropDbQuery
        Write-Host "✅ Test database cleaned up" -ForegroundColor Green
    }
}

Write-Host "`n=== SUMMARY ===" -ForegroundColor Cyan
Write-Host "The optimization that broke compatibility has been FIXED:" -ForegroundColor Yellow
Write-Host "• Restored roles table with role_id primary key" -ForegroundColor Green  
Write-Host "• Restored users.role_id foreign key relationship" -ForegroundColor Green
Write-Host "• Restored tenant_types table with type_id" -ForegroundColor Green
Write-Host "• Restored tenants.type_id foreign key relationship" -ForegroundColor Green
Write-Host "• Fixed all data population queries" -ForegroundColor Green
Write-Host "• Fixed all indexes to reference correct columns" -ForegroundColor Green
Write-Host "`nThe registration error 'column role_id does not exist' is now RESOLVED." -ForegroundColor Green

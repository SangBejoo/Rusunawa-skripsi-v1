-- Migration: Add NIM uniqueness constraint for mahasiswa tenants
-- This ensures no duplicate student ID numbers (NIM) can exist

-- Step 1: Check for existing duplicate NIMs before applying constraint
SELECT nim, COUNT(*) as duplicate_count
FROM tenants 
WHERE nim IS NOT NULL 
GROUP BY nim 
HAVING COUNT(*) > 1;

-- Step 2: If there are duplicates, you need to fix them manually first
-- Example: UPDATE tenants SET nim = 'corrected_nim' WHERE tenant_id = X;

-- Step 3: Add the unique constraint (partial index that ignores NULL values)
-- This allows non_mahasiswa to have nim = NULL while ensuring mahasiswa have unique NIMs
CREATE UNIQUE INDEX IF NOT EXISTS idx_tenants_nim_unique 
ON tenants(nim) 
WHERE nim IS NOT NULL;

-- Step 4: Verify the constraint works
-- This should succeed (different NIMs):
-- INSERT INTO tenants (user_id, type_id, gender, nim) VALUES (1, 1, 'L', 'NIM001');
-- INSERT INTO tenants (user_id, type_id, gender, nim) VALUES (2, 1, 'P', 'NIM002');

-- This should fail (duplicate NIM):
-- INSERT INTO tenants (user_id, type_id, gender, nim) VALUES (3, 1, 'L', 'NIM001');

-- Step 5: Check current tenant data for compliance
SELECT 
    tenant_id,
    nim,
    tt.name as tenant_type,
    CASE 
        WHEN tt.name = 'mahasiswa' AND nim IS NULL THEN 'ERROR: Missing NIM'
        WHEN tt.name = 'non_mahasiswa' AND nim IS NOT NULL THEN 'WARNING: Non-student has NIM'
        ELSE 'OK'
    END as nim_validation_status
FROM tenants t
JOIN tenant_types tt ON t.type_id = tt.type_id
ORDER BY nim_validation_status DESC, nim;

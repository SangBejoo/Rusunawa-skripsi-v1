# Schema Migration Strategy Guide

## Current Situation
- **OLD**: `20250506000001_rusunawa_tables.sql` (working but messy)
- **NEW**: `OPTIMIZED_SCHEMA.sql` (clean but needs testing)
- **BRIDGE**: `SAFE_MIGRATION.sql` (safe migration) ✅
- **BROKEN**: `20250613000001_schema_optimization.sql` (incomplete, don't use) ❌

## DO NOT DELETE YET - Here's Why:

### 1. **Data Safety**
- Your old schema contains live data
- Deleting it could cause data loss
- Need gradual migration approach

### 2. **Production Risk**
- Never replace working schemas without testing
- Need rollback capability
- Preserve audit trail

## Safe Migration Steps:

### Step 1: Test New Schema in Development
```powershell
# Create test database
psql -U postgres -c "CREATE DATABASE rusunawa_test;"

# Apply optimized schema
psql -U postgres -d rusunawa_test -f "migration/db/script/OPTIMIZED_SCHEMA.sql"

# Test your application
go test ./...
```

### Step 2: Apply Incremental Migration in Development
```powershell
# Apply SAFE migration to your existing dev DB
psql -U postgres -d rusunawa_dev -f "migration/db/script/SAFE_MIGRATION.sql"

# Verify everything still works
go run main.go
```

### Step 3: Benchmark Performance
```powershell
# Before optimization
psql -d rusunawa_dev -c "EXPLAIN ANALYZE SELECT * FROM payments WHERE tenant_id = 1;"

# After optimization  
psql -d rusunawa_dev -c "EXPLAIN ANALYZE SELECT * FROM payment_summary_v2 WHERE tenant_id = 1;"
```

### Step 4: Production Migration (When Ready)
```powershell
# 1. Backup production database
pg_dump rusunawa_prod > backup_$(Get-Date -Format "yyyyMMdd_HHmmss").sql

# 2. Apply SAFE migration
psql -d rusunawa_prod -f "migration/db/script/SAFE_MIGRATION.sql"

# 3. Monitor and verify
```

### Step 5: Cleanup (After 30 Days of Stable Operation)
```powershell
# Only then consider removing old files
# But keep backups!
```

## When to Delete Old Schema:

### ✅ Safe to Delete When:
- [ ] New schema tested for 30+ days in production
- [ ] All performance metrics improved
- [ ] Zero data integrity issues
- [ ] Full team approval
- [ ] Complete backup retained

### ❌ Never Delete If:
- Any production issues remain
- Performance degraded anywhere
- Data inconsistencies found
- Team not 100% confident

## File Naming Convention:
```
20250506000001_rusunawa_tables.sql          # Original (keep for now)
SAFE_MIGRATION.sql                           # Safe migration bridge ✅
OPTIMIZED_SCHEMA.sql                         # Reference/future
backup_20250613_143000.sql                  # Safety backup
20250613000001_schema_optimization.sql      # BROKEN - DELETE THIS ❌
```

## Rollback Plan:
If something goes wrong:
```powershell
# 1. Stop application
# 2. Restore from backup
pg_restore -d rusunawa_prod backup_20250613_143000.sql

# 3. Restart with old schema
# 4. Investigate issues
# 5. Fix and retry
```

## Truth Check:
- **Your old schema works** but has technical debt
- **The optimized schema is better** but needs validation
- **Incremental migration** is the safest approach
- **Deleting working code prematurely** is dangerous

Keep the old file until the new approach is bulletproof in production.

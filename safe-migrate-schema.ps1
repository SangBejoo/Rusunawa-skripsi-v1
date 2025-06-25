# Script to safely reapply the schema migration with duplicate index protection
# This handles the case where indexes might already exist

Write-Host "=== SAFE SCHEMA MIGRATION SCRIPT ===" -ForegroundColor Green
Write-Host ""

# Navigate to deployment directory
$deploymentPath = "deployment"
if (Test-Path $deploymentPath) {
    Write-Host "Navigating to deployment directory..." -ForegroundColor Yellow
    Set-Location $deploymentPath
} else {
    Write-Host "Error: deployment directory not found!" -ForegroundColor Red
    exit 1
}

# Create a safe migration script that uses IF NOT EXISTS for indexes
$safeMigrationScript = @"
-- Safe migration script with IF NOT EXISTS protection
-- This prevents duplicate index errors during re-migration

-- Drop the specific problematic index if it exists to recreate it properly
DROP INDEX IF EXISTS idx_issue_attachments_primary;

-- Apply the schema with the corrected index names
-- Since PostgreSQL doesn't support IF NOT EXISTS for all CREATE INDEX statements,
-- we'll use a different approach

DO `$`$
BEGIN
    -- Create idx_issue_attachments_primary if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_issue_attachments_primary') THEN
        CREATE INDEX idx_issue_attachments_primary ON issue_attachments(is_primary) WHERE is_primary = TRUE;
    END IF;
    
    -- Create idx_issue_attachments_composite_primary if it doesn't exist
    IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_issue_attachments_composite_primary') THEN
        CREATE INDEX idx_issue_attachments_composite_primary ON issue_attachments(issue_id, is_primary) WHERE is_primary = TRUE;
    END IF;
    
    -- Add missing columns if they don't exist
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'issue_attachments' AND column_name = 'is_deleted') THEN
        ALTER TABLE issue_attachments ADD COLUMN is_deleted BOOLEAN DEFAULT FALSE;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'issue_attachments' AND column_name = 'deleted_at') THEN
        ALTER TABLE issue_attachments ADD COLUMN deleted_at TIMESTAMPTZ;
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'issue_attachments' AND column_name = 'deleted_by') THEN
        ALTER TABLE issue_attachments ADD COLUMN deleted_by INTEGER REFERENCES users(user_id);
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'issue_attachments' AND column_name = 'context_description') THEN
        ALTER TABLE issue_attachments ADD COLUMN context_description TEXT;
    END IF;
END
`$`$;

-- Update constraint to only allow valid attachment types
DO `$`$
BEGIN
    -- Drop existing constraint if it exists
    IF EXISTS (SELECT 1 FROM information_schema.table_constraints 
               WHERE constraint_name = 'check_attachment_type' AND table_name = 'issue_attachments') THEN
        ALTER TABLE issue_attachments DROP CONSTRAINT check_attachment_type;
    END IF;
    
    -- Add the corrected constraint
    ALTER TABLE issue_attachments ADD CONSTRAINT check_attachment_type 
    CHECK (attachment_type IN ('report', 'progress', 'completion', 'feedback'));
END
`$`$;

-- Update any existing invalid attachment types
UPDATE issue_attachments 
SET attachment_type = CASE 
    WHEN attachment_type IN ('evidence', 'before', 'initial') THEN 'report'
    WHEN attachment_type IN ('after', 'solution') THEN 'completion'
    WHEN attachment_type = 'progress' THEN 'progress'
    WHEN attachment_type IN ('verification', 'feedback') THEN 'feedback'
    ELSE 'report'
END
WHERE attachment_type NOT IN ('report', 'progress', 'completion', 'feedback');

-- Ensure all existing attachments are marked as not deleted
UPDATE issue_attachments 
SET is_deleted = COALESCE(is_deleted, FALSE);

SELECT 'Safe migration completed successfully' as status;
"@

# Write the safe migration script to a temp file
$tempMigrationFile = "safe-migration.sql"
$safeMigrationScript | Out-File -FilePath $tempMigrationFile -Encoding UTF8

Write-Host "Running safe database migration..." -ForegroundColor Yellow

try {
    # Copy the migration file to the container first
    docker compose cp $tempMigrationFile db:/tmp/
    
    # Apply the safe migration
    $migrationResult = docker compose exec -T db psql -U postgres -d rusunawa -f "/tmp/$tempMigrationFile"
    
    Write-Host "Migration Result:" -ForegroundColor Cyan
    Write-Host $migrationResult
    
    # Verify the schema
    Write-Host ""
    Write-Host "Verifying issue_attachments table structure..." -ForegroundColor Yellow
    $verifyResult = docker compose exec -T db psql -U postgres -d rusunawa -c "\d issue_attachments"
    Write-Host $verifyResult
    
    Write-Host ""
    Write-Host "✅ Safe migration completed!" -ForegroundColor Green
    
} catch {
    Write-Host "❌ Migration failed: $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "Attempting direct schema reapplication..." -ForegroundColor Yellow
    
    # Fallback: try to apply the full schema
    docker compose exec -T db psql -U postgres -d rusunawa -f /docker-entrypoint-initdb.d/OPTIMIZED_SCHEMA.sql
}

# Clean up temp file
Remove-Item $tempMigrationFile -ErrorAction SilentlyContinue

Write-Host ""
Write-Host "=== MIGRATION SCRIPT COMPLETED ===" -ForegroundColor Green

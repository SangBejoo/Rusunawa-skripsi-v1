-- SQL Script to fix NULL values in closed issues
-- Run this to populate missing fields for issue_id = 5

UPDATE issues 
SET 
    last_updated_by = COALESCE(last_updated_by, reported_by),
    last_update_notes = COALESCE(last_update_notes, 'Issue marked as closed'),
    assigned_to = COALESCE(assigned_to, 1), -- Default to admin user
    assigned_at = COALESCE(assigned_at, reported_at),
    completion_verified_by = COALESCE(completion_verified_by, 1), -- Default to admin
    completion_verified_at = COALESCE(completion_verified_at, resolved_at),
    actual_resolution_hours = COALESCE(actual_resolution_hours, 
        EXTRACT(EPOCH FROM (resolved_at - reported_at))/3600),
    has_image_attachment = (
        SELECT COUNT(*) > 0 
        FROM issue_attachments 
        WHERE issue_id = issues.issue_id 
        AND is_deleted = FALSE
    )
WHERE issue_id = 5 AND status = 'closed';

-- Update all closed issues with missing data
UPDATE issues 
SET 
    last_updated_by = COALESCE(last_updated_by, reported_by),
    last_update_notes = COALESCE(last_update_notes, 'Issue completed and closed'),
    assigned_to = COALESCE(assigned_to, 1), -- Default to admin user
    assigned_at = COALESCE(assigned_at, reported_at),
    completion_verified_by = COALESCE(completion_verified_by, assigned_to, reported_by),
    completion_verified_at = COALESCE(completion_verified_at, resolved_at),
    actual_resolution_hours = COALESCE(actual_resolution_hours, 
        CASE 
            WHEN resolved_at IS NOT NULL THEN 
                EXTRACT(EPOCH FROM (resolved_at - reported_at))/3600
            ELSE NULL 
        END),
    has_image_attachment = (
        SELECT COUNT(*) > 0 
        FROM issue_attachments 
        WHERE issue_id = issues.issue_id 
        AND is_deleted = FALSE
    )
WHERE status IN ('resolved', 'closed');

-- Show the updated issue
SELECT 
    issue_id,
    status,
    reported_at,
    resolved_at,
    last_updated_by,
    last_update_notes,
    assigned_to,
    assigned_at,
    completion_verified_by,
    completion_verified_at,
    actual_resolution_hours,
    has_image_attachment
FROM issues 
WHERE issue_id = 5;

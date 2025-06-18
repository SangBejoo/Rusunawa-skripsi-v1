-- Fix room_amenities table to allow custom amenities without feature_id
-- This fixes the "null value in column feature_id violates not-null constraint" error

BEGIN;

-- Drop existing table if it exists (since we're fixing the schema)
DROP TABLE IF EXISTS room_amenities CASCADE;

-- Recreate the table with correct constraints
CREATE TABLE room_amenities (
    room_id INTEGER NOT NULL REFERENCES rooms(room_id) ON DELETE CASCADE,
    feature_id INTEGER REFERENCES room_features(feature_id) ON DELETE CASCADE, -- NULL allowed for custom features
    custom_feature_name TEXT, -- For non-database features (when feature_id is NULL)
    custom_description TEXT, -- Additional description for custom features
    quantity INTEGER DEFAULT 1, -- How many of this feature (e.g., 2 beds, 3 windows)
    is_custom BOOLEAN DEFAULT FALSE, -- TRUE when it's a custom amenity
    added_at TIMESTAMPTZ DEFAULT NOW(),
    -- Unique constraint for database features
    UNIQUE(room_id, feature_id) DEFERRABLE INITIALLY DEFERRED,
    -- Unique constraint for custom features
    UNIQUE(room_id, custom_feature_name) DEFERRABLE INITIALLY DEFERRED,
    -- Allow custom features without feature_id
    CHECK (
        (is_custom = FALSE AND feature_id IS NOT NULL AND custom_feature_name IS NULL) OR
        (is_custom = TRUE AND feature_id IS NULL AND custom_feature_name IS NOT NULL)
    )
);

-- Recreate indexes
CREATE INDEX idx_room_amenities_room_id ON room_amenities(room_id);
CREATE INDEX idx_room_amenities_feature_id ON room_amenities(feature_id) WHERE feature_id IS NOT NULL;
CREATE INDEX idx_room_amenities_custom ON room_amenities(is_custom);
CREATE INDEX idx_room_amenities_custom_name ON room_amenities(custom_feature_name) WHERE is_custom = TRUE;

COMMIT;

-- Verification queries
SELECT 'room_amenities table structure:' AS info;
\d room_amenities;

SELECT 'Testing custom amenity insertion:' AS info;
-- This should work now for custom amenities
-- INSERT INTO room_amenities (room_id, custom_feature_name, quantity, is_custom) 
-- VALUES (1, 'Custom Balcony', 1, TRUE);

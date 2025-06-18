-- Simplify room amenities by removing room_features dependency
-- Make room_amenities self-contained

-- Drop the foreign key constraint first
ALTER TABLE room_amenities DROP CONSTRAINT IF EXISTS room_amenities_feature_id_fkey;

-- Drop the feature_id column since we'll only use name and description directly
ALTER TABLE room_amenities DROP COLUMN IF EXISTS feature_id;

-- Rename custom columns to standard names since they're now the only columns
ALTER TABLE room_amenities RENAME COLUMN custom_feature_name TO name;
ALTER TABLE room_amenities RENAME COLUMN custom_description TO description;

-- Drop the is_custom column since everything is now "custom"
ALTER TABLE room_amenities DROP COLUMN IF EXISTS is_custom;

-- Make name NOT NULL since every amenity must have a name
ALTER TABLE room_amenities ALTER COLUMN name SET NOT NULL;

-- Add a unique constraint to prevent duplicate amenities in the same room
ALTER TABLE room_amenities ADD CONSTRAINT unique_room_amenity 
    UNIQUE (room_id, name);

-- Add check constraint to ensure quantity is positive
ALTER TABLE room_amenities ADD CONSTRAINT positive_quantity 
    CHECK (quantity > 0);

-- Update the table comment
COMMENT ON TABLE room_amenities IS 'Room amenities with name, description and quantity';

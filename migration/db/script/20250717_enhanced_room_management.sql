-- ============================================================================
-- ENHANCED ROOM MANAGEMENT SYSTEM WITH BUILDING AND FLOOR SUPPORT
-- ============================================================================
-- Created: 2025-07-17
-- Purpose: Add building and floor management to room system with unique naming
-- Features:
-- 1. Building management (Gedung Perempuan, Gedung Laki-laki)
-- 2. Floor information for better organization
-- 3. Unique room names with proper constraint
-- 4. Room numbering system (e.g., "GP3-101", "GL2-205")
-- 5. Enhanced room queries and relationships

-- ============================================================================
-- 1. CREATE BUILDING MANAGEMENT TABLES
-- ============================================================================

-- Buildings table (Gedung)
CREATE TABLE IF NOT EXISTS buildings (
    building_id SERIAL PRIMARY KEY,
    building_code VARCHAR(10) UNIQUE NOT NULL, -- GP (Gedung Perempuan), GL (Gedung Laki-laki)
    building_name VARCHAR(100) NOT NULL, -- Full name like "Gedung Perempuan Pusat 1"
    gender_type VARCHAR(20) NOT NULL CHECK (gender_type IN ('perempuan', 'laki_laki', 'mixed')),
    address TEXT,
    description TEXT,
    total_floors INTEGER NOT NULL DEFAULT 1 CHECK (total_floors >= 1 AND total_floors <= 10),
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Floors table for detailed floor management
CREATE TABLE IF NOT EXISTS building_floors (
    floor_id SERIAL PRIMARY KEY,
    building_id INTEGER NOT NULL REFERENCES buildings(building_id) ON DELETE CASCADE,
    floor_number INTEGER NOT NULL CHECK (floor_number >= 1 AND floor_number <= 10),
    floor_name VARCHAR(50), -- Optional: "Lantai 1", "Ground Floor", etc.
    description TEXT,
    total_rooms INTEGER DEFAULT 0,
    is_available BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    
    UNIQUE(building_id, floor_number) -- Prevent duplicate floor numbers per building
);

-- ============================================================================
-- 2. ALTER ROOMS TABLE TO ADD BUILDING AND FLOOR SUPPORT
-- ============================================================================

-- Add new columns to rooms table
ALTER TABLE rooms 
ADD COLUMN IF NOT EXISTS building_id INTEGER REFERENCES buildings(building_id),
ADD COLUMN IF NOT EXISTS floor_id INTEGER REFERENCES building_floors(floor_id),
ADD COLUMN IF NOT EXISTS room_number VARCHAR(10), -- Room number on floor (e.g., "01", "02", "A1")
ADD COLUMN IF NOT EXISTS full_room_code VARCHAR(20), -- Generated code like "GP1-201"
ADD COLUMN IF NOT EXISTS floor_number INTEGER; -- Denormalized for easy queries

-- Add unique constraint for room names (prevent duplicates)
-- First, let's handle any existing duplicate names
DO $$
BEGIN
    -- Check if there are any duplicate room names
    IF EXISTS (
        SELECT name 
        FROM rooms 
        GROUP BY name 
        HAVING COUNT(*) > 1
    ) THEN
        -- Add sequence number to duplicate room names
        UPDATE rooms 
        SET name = name || '_' || row_number() OVER (PARTITION BY name ORDER BY room_id)
        WHERE name IN (
            SELECT name 
            FROM rooms 
            GROUP BY name 
            HAVING COUNT(*) > 1
        );
    END IF;
END $$;

-- Now add the unique constraint
ALTER TABLE rooms ADD CONSTRAINT unique_room_name UNIQUE (name);
ALTER TABLE rooms ADD CONSTRAINT unique_full_room_code UNIQUE (full_room_code);

-- ============================================================================
-- 3. INSERT DEFAULT BUILDING DATA
-- ============================================================================

-- Insert default buildings
INSERT INTO buildings (building_code, building_name, gender_type, total_floors, description) VALUES
('GP1', 'Gedung Perempuan Pusat 1', 'perempuan', 4, 'Gedung utama untuk mahasiswi perempuan dengan 4 lantai'),
('GP2', 'Gedung Perempuan Pusat 2', 'perempuan', 3, 'Gedung kedua untuk mahasiswi perempuan dengan 3 lantai'),
('GL1', 'Gedung Laki-laki Pusat 1', 'laki_laki', 4, 'Gedung utama untuk mahasiswa laki-laki dengan 4 lantai'),
('GL2', 'Gedung Laki-laki Pusat 2', 'laki_laki', 3, 'Gedung kedua untuk mahasiswa laki-laki dengan 3 lantai'),
('ADM', 'Gedung Administrasi', 'mixed', 2, 'Gedung administrasi dengan ruang rapat dan kantor')
ON CONFLICT (building_code) DO NOTHING;

-- Insert floors for each building
DO $$
DECLARE
    building_rec RECORD;
    floor_num INTEGER;
BEGIN
    FOR building_rec IN SELECT building_id, building_code, total_floors FROM buildings
    LOOP
        FOR floor_num IN 1..building_rec.total_floors
        LOOP
            INSERT INTO building_floors (building_id, floor_number, floor_name, description)
            VALUES (
                building_rec.building_id,
                floor_num,
                'Lantai ' || floor_num,
                'Lantai ' || floor_num || ' di ' || building_rec.building_code
            )
            ON CONFLICT (building_id, floor_number) DO NOTHING;
        END LOOP;
    END LOOP;
END $$;

-- ============================================================================
-- 4. CREATE FUNCTIONS FOR ROOM CODE GENERATION
-- ============================================================================

-- Function to generate full room code
CREATE OR REPLACE FUNCTION generate_room_code(
    p_building_code VARCHAR(10),
    p_floor_number INTEGER,
    p_room_number VARCHAR(10)
) RETURNS VARCHAR(20) AS $$
BEGIN
    RETURN p_building_code || p_floor_number || '-' || p_room_number;
END;
$$ LANGUAGE plpgsql IMMUTABLE;

-- Function to auto-generate room number for a floor
CREATE OR REPLACE FUNCTION get_next_room_number(p_floor_id INTEGER) RETURNS VARCHAR(10) AS $$
DECLARE
    next_num INTEGER;
BEGIN
    SELECT COALESCE(MAX(CAST(room_number AS INTEGER)), 0) + 1
    INTO next_num
    FROM rooms 
    WHERE floor_id = p_floor_id 
      AND room_number ~ '^\d+$'; -- Only numeric room numbers
      
    RETURN LPAD(next_num::TEXT, 2, '0'); -- Return as "01", "02", etc.
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- 5. CREATE TRIGGER FOR AUTO-UPDATING ROOM CODES
-- ============================================================================

-- Function to automatically update room codes and floor info
CREATE OR REPLACE FUNCTION update_room_codes() RETURNS TRIGGER AS $$
DECLARE
    building_rec RECORD;
    floor_rec RECORD;
BEGIN
    -- If building_id or floor_id changed, update related fields
    IF NEW.building_id IS NOT NULL AND NEW.floor_id IS NOT NULL THEN
        -- Get building info
        SELECT building_code INTO building_rec.building_code
        FROM buildings WHERE building_id = NEW.building_id;
        
        -- Get floor info
        SELECT floor_number INTO floor_rec.floor_number
        FROM building_floors WHERE floor_id = NEW.floor_id;
        
        -- Update floor_number (denormalized)
        NEW.floor_number := floor_rec.floor_number;
        
        -- Auto-generate room_number if not provided
        IF NEW.room_number IS NULL OR NEW.room_number = '' THEN
            NEW.room_number := get_next_room_number(NEW.floor_id);
        END IF;
        
        -- Generate full_room_code
        NEW.full_room_code := generate_room_code(
            building_rec.building_code,
            floor_rec.floor_number,
            NEW.room_number
        );
        
        -- Auto-generate name if not provided or if it's generic
        IF NEW.name IS NULL OR NEW.name = '' OR NEW.name = 'New Room' THEN
            NEW.name := 'Kamar ' || NEW.full_room_code;
        END IF;
    END IF;
    
    -- Update updated_at timestamp
    NEW.updated_at := NOW();
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger
DROP TRIGGER IF EXISTS trigger_update_room_codes ON rooms;
CREATE TRIGGER trigger_update_room_codes
    BEFORE INSERT OR UPDATE ON rooms
    FOR EACH ROW
    EXECUTE FUNCTION update_room_codes();

-- ============================================================================
-- 6. CREATE HELPER VIEWS FOR ENHANCED ROOM QUERIES
-- ============================================================================

-- Enhanced room view with all building and floor information
CREATE OR REPLACE VIEW v_rooms_enhanced AS
SELECT 
    r.room_id,
    r.name,
    r.room_number,
    r.full_room_code,
    r.classification_id,
    r.capacity,
    r.description,
    r.is_available,
    r.created_at,
    r.updated_at,
    
    -- Building information
    b.building_id,
    b.building_code,
    b.building_name,
    b.gender_type as building_gender,
    
    -- Floor information
    f.floor_id,
    f.floor_number,
    f.floor_name,
    
    -- Classification information
    rc.name as classification_name,
    
    -- Stats
    (SELECT COUNT(*) FROM room_amenities ra WHERE ra.room_id = r.room_id) as amenity_count,
    (SELECT COUNT(*) FROM room_images ri WHERE ri.room_id = r.room_id) as image_count,
    (SELECT COUNT(*) FROM bookings bk WHERE bk.room_id = r.room_id AND bk.status = 'approved') as booking_count
    
FROM rooms r
LEFT JOIN buildings b ON r.building_id = b.building_id
LEFT JOIN building_floors f ON r.floor_id = f.floor_id
LEFT JOIN room_classifications rc ON r.classification_id = rc.classification_id
ORDER BY b.building_code, f.floor_number, r.room_number;

-- View for building statistics
CREATE OR REPLACE VIEW v_building_stats AS
SELECT 
    b.building_id,
    b.building_code,
    b.building_name,
    b.gender_type,
    b.total_floors,
    
    -- Room statistics
    COUNT(r.room_id) as total_rooms,
    COUNT(CASE WHEN r.is_available THEN 1 END) as available_rooms,
    COUNT(CASE WHEN NOT r.is_available THEN 1 END) as occupied_rooms,
    SUM(r.capacity) as total_capacity,
    
    -- Classification breakdown
    COUNT(CASE WHEN rc.name = 'perempuan' THEN 1 END) as female_rooms,
    COUNT(CASE WHEN rc.name = 'laki_laki' THEN 1 END) as male_rooms,
    COUNT(CASE WHEN rc.name = 'VIP' THEN 1 END) as vip_rooms,
    COUNT(CASE WHEN rc.name = 'ruang_rapat' THEN 1 END) as meeting_rooms
    
FROM buildings b
LEFT JOIN rooms r ON b.building_id = r.building_id
LEFT JOIN room_classifications rc ON r.classification_id = rc.classification_id
WHERE b.is_active = true
GROUP BY b.building_id, b.building_code, b.building_name, b.gender_type, b.total_floors
ORDER BY b.building_code;

-- View for floor statistics
CREATE OR REPLACE VIEW v_floor_stats AS
SELECT 
    f.floor_id,
    f.building_id,
    f.floor_number,
    f.floor_name,
    b.building_code,
    b.building_name,
    
    -- Room statistics for this floor
    COUNT(r.room_id) as total_rooms,
    COUNT(CASE WHEN r.is_available THEN 1 END) as available_rooms,
    SUM(r.capacity) as total_capacity,
    
    -- Update floor total_rooms if needed
    f.total_rooms as recorded_total_rooms
    
FROM building_floors f
JOIN buildings b ON f.building_id = b.building_id
LEFT JOIN rooms r ON f.floor_id = r.floor_id
GROUP BY f.floor_id, f.building_id, f.floor_number, f.floor_name, 
         b.building_code, b.building_name, f.total_rooms
ORDER BY b.building_code, f.floor_number;

-- ============================================================================
-- 7. CREATE INDEXES FOR PERFORMANCE
-- ============================================================================

-- Building indexes
CREATE INDEX IF NOT EXISTS idx_buildings_code ON buildings(building_code);
CREATE INDEX IF NOT EXISTS idx_buildings_gender ON buildings(gender_type);
CREATE INDEX IF NOT EXISTS idx_buildings_active ON buildings(is_active);

-- Floor indexes
CREATE INDEX IF NOT EXISTS idx_floors_building ON building_floors(building_id);
CREATE INDEX IF NOT EXISTS idx_floors_number ON building_floors(building_id, floor_number);

-- Enhanced room indexes
CREATE INDEX IF NOT EXISTS idx_rooms_building ON rooms(building_id);
CREATE INDEX IF NOT EXISTS idx_rooms_floor ON rooms(floor_id);
CREATE INDEX IF NOT EXISTS idx_rooms_room_number ON rooms(room_number);
CREATE INDEX IF NOT EXISTS idx_rooms_full_code ON rooms(full_room_code);
CREATE INDEX IF NOT EXISTS idx_rooms_floor_number ON rooms(floor_number);
CREATE INDEX IF NOT EXISTS idx_rooms_building_floor ON rooms(building_id, floor_number);
CREATE INDEX IF NOT EXISTS idx_rooms_name_unique ON rooms(name);

-- ============================================================================
-- 8. UPDATE EXISTING ROOMS DATA (IF ANY)
-- ============================================================================

-- Function to migrate existing rooms to new structure
CREATE OR REPLACE FUNCTION migrate_existing_rooms_to_buildings() RETURNS VOID AS $$
DECLARE
    room_rec RECORD;
    default_building_id INTEGER;
    default_floor_id INTEGER;
BEGIN
    -- Get default building based on room classification
    FOR room_rec IN 
        SELECT r.room_id, r.name, r.classification_id, rc.name as classification_name
        FROM rooms r
        JOIN room_classifications rc ON r.classification_id = rc.classification_id
        WHERE r.building_id IS NULL
    LOOP
        -- Assign building based on classification
        IF room_rec.classification_name = 'perempuan' THEN
            SELECT building_id INTO default_building_id FROM buildings WHERE building_code = 'GP1';
            SELECT floor_id INTO default_floor_id FROM building_floors 
            WHERE building_id = default_building_id AND floor_number = 2;
        ELSIF room_rec.classification_name = 'laki_laki' THEN
            SELECT building_id INTO default_building_id FROM buildings WHERE building_code = 'GL1';
            SELECT floor_id INTO default_floor_id FROM building_floors 
            WHERE building_id = default_building_id AND floor_number = 2;
        ELSIF room_rec.classification_name IN ('VIP', 'ruang_rapat') THEN
            SELECT building_id INTO default_building_id FROM buildings WHERE building_code = 'ADM';
            SELECT floor_id INTO default_floor_id FROM building_floors 
            WHERE building_id = default_building_id AND floor_number = 1;
        ELSE
            -- Default to GP1 Floor 1
            SELECT building_id INTO default_building_id FROM buildings WHERE building_code = 'GP1';
            SELECT floor_id INTO default_floor_id FROM building_floors 
            WHERE building_id = default_building_id AND floor_number = 1;
        END IF;
        
        -- Update room with building and floor information
        UPDATE rooms 
        SET 
            building_id = default_building_id,
            floor_id = default_floor_id
        WHERE room_id = room_rec.room_id;
        
        RAISE NOTICE 'Migrated room % to building % floor %', 
            room_rec.name, default_building_id, default_floor_id;
    END LOOP;
END;
$$ LANGUAGE plpgsql;

-- Run migration for existing rooms
SELECT migrate_existing_rooms_to_buildings();

-- ============================================================================
-- 9. VALIDATION AND CONSTRAINTS
-- ============================================================================

-- Add constraint to ensure room classification matches building gender
ALTER TABLE rooms ADD CONSTRAINT check_room_building_gender 
CHECK (
    (building_id IS NULL) OR
    (classification_id IN (
        SELECT rc.classification_id 
        FROM room_classifications rc, buildings b
        WHERE rooms.building_id = b.building_id
        AND (
            (b.gender_type = 'mixed') OR
            (b.gender_type = 'perempuan' AND rc.name IN ('perempuan', 'VIP', 'ruang_rapat')) OR
            (b.gender_type = 'laki_laki' AND rc.name IN ('laki_laki', 'VIP', 'ruang_rapat'))
        )
    ))
);

-- Add constraint to ensure floor belongs to the same building
ALTER TABLE rooms ADD CONSTRAINT check_room_floor_building
CHECK (
    (floor_id IS NULL OR building_id IS NULL) OR
    (floor_id IN (
        SELECT bf.floor_id 
        FROM building_floors bf 
        WHERE bf.building_id = rooms.building_id
    ))
);

-- ============================================================================
-- 10. CREATE SAMPLE ROOMS FOR TESTING
-- ============================================================================

-- Function to create sample rooms
CREATE OR REPLACE FUNCTION create_sample_rooms() RETURNS VOID AS $$
DECLARE
    gp1_building_id INTEGER;
    gl1_building_id INTEGER;
    adm_building_id INTEGER;
    floor_rec RECORD;
    room_count INTEGER := 0;
BEGIN
    -- Get building IDs
    SELECT building_id INTO gp1_building_id FROM buildings WHERE building_code = 'GP1';
    SELECT building_id INTO gl1_building_id FROM buildings WHERE building_code = 'GL1';
    SELECT building_id INTO adm_building_id FROM buildings WHERE building_code = 'ADM';
    
    -- Check if we already have rooms, skip if we do
    SELECT COUNT(*) INTO room_count FROM rooms WHERE building_id IS NOT NULL;
    IF room_count > 0 THEN
        RAISE NOTICE 'Sample rooms already exist, skipping creation';
        RETURN;
    END IF;
    
    -- Create sample rooms for Gedung Perempuan (GP1)
    FOR floor_rec IN 
        SELECT floor_id, floor_number 
        FROM building_floors 
        WHERE building_id = gp1_building_id 
        ORDER BY floor_number
    LOOP
        -- Create 4 rooms per floor for female building
        FOR i IN 1..4 LOOP
            INSERT INTO rooms (
                name, classification_id, building_id, floor_id, 
                room_number, capacity, description, is_available
            ) VALUES (
                'Kamar GP' || floor_rec.floor_number || '-' || LPAD(i::TEXT, 2, '0'),
                (SELECT classification_id FROM room_classifications WHERE name = 'perempuan'),
                gp1_building_id,
                floor_rec.floor_id,
                LPAD(i::TEXT, 2, '0'),
                4,
                'Kamar mahasiswi lantai ' || floor_rec.floor_number || ' nomor ' || i,
                true
            );
        END LOOP;
    END LOOP;
    
    -- Create sample rooms for Gedung Laki-laki (GL1)
    FOR floor_rec IN 
        SELECT floor_id, floor_number 
        FROM building_floors 
        WHERE building_id = gl1_building_id 
        ORDER BY floor_number
    LOOP
        -- Create 4 rooms per floor for male building
        FOR i IN 1..4 LOOP
            INSERT INTO rooms (
                name, classification_id, building_id, floor_id, 
                room_number, capacity, description, is_available
            ) VALUES (
                'Kamar GL' || floor_rec.floor_number || '-' || LPAD(i::TEXT, 2, '0'),
                (SELECT classification_id FROM room_classifications WHERE name = 'laki_laki'),
                gl1_building_id,
                floor_rec.floor_id,
                LPAD(i::TEXT, 2, '0'),
                4,
                'Kamar mahasiswa lantai ' || floor_rec.floor_number || ' nomor ' || i,
                true
            );
        END LOOP;
    END LOOP;
    
    -- Create sample meeting rooms in Admin building
    INSERT INTO rooms (
        name, classification_id, building_id, floor_id, 
        room_number, capacity, description, is_available
    ) VALUES 
    (
        'Ruang Rapat Utama',
        (SELECT classification_id FROM room_classifications WHERE name = 'ruang_rapat'),
        adm_building_id,
        (SELECT floor_id FROM building_floors WHERE building_id = adm_building_id AND floor_number = 1),
        'RM1',
        20,
        'Ruang rapat utama dengan kapasitas 20 orang',
        true
    ),
    (
        'Ruang VIP Executive',
        (SELECT classification_id FROM room_classifications WHERE name = 'VIP'),
        adm_building_id,
        (SELECT floor_id FROM building_floors WHERE building_id = adm_building_id AND floor_number = 2),
        'VIP1',
        2,
        'Kamar VIP untuk tamu khusus dengan fasilitas premium',
        true
    );
    
    RAISE NOTICE 'Sample rooms created successfully';
END;
$$ LANGUAGE plpgsql;

-- Create sample rooms only if none exist
-- SELECT create_sample_rooms();

-- ============================================================================
-- SUMMARY AND VERIFICATION
-- ============================================================================

-- Display summary of the enhanced room management system
DO $$
BEGIN
    RAISE NOTICE '=== ENHANCED ROOM MANAGEMENT SYSTEM CREATED ===';
    RAISE NOTICE 'Buildings: %', (SELECT COUNT(*) FROM buildings);
    RAISE NOTICE 'Floors: %', (SELECT COUNT(*) FROM building_floors);
    RAISE NOTICE 'Rooms: %', (SELECT COUNT(*) FROM rooms);
    RAISE NOTICE '=== FEATURES ADDED ===';
    RAISE NOTICE '✅ Building management (Gedung Perempuan, Gedung Laki-laki)';
    RAISE NOTICE '✅ Floor information with relationships';
    RAISE NOTICE '✅ Unique room names constraint';
    RAISE NOTICE '✅ Auto-generated room codes (e.g., GP1-201)';
    RAISE NOTICE '✅ Enhanced views and statistics';
    RAISE NOTICE '✅ Performance indexes';
    RAISE NOTICE '✅ Data validation constraints';
    RAISE NOTICE '=== READY FOR USE ===';
END $$;

-- Test query to show enhanced room information
SELECT 
    building_code as "Gedung",
    floor_number as "Lantai", 
    full_room_code as "Kode Kamar",
    name as "Nama Kamar",
    classification_name as "Tipe",
    capacity as "Kapasitas"
FROM v_rooms_enhanced 
ORDER BY building_code, floor_number, room_number
LIMIT 10;

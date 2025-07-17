CREATE OR REPLACE FUNCTION update_room_codes() RETURNS TRIGGER AS $$
DECLARE
    building_code_var VARCHAR(10);
    floor_number_var INTEGER;
BEGIN
    -- If building_id or floor_id changed, update related fields
    IF NEW.building_id IS NOT NULL AND NEW.floor_id IS NOT NULL THEN
        -- Get building info
        SELECT building_code INTO building_code_var
        FROM buildings WHERE building_id = NEW.building_id;
        
        -- Get floor info
        SELECT floor_number INTO floor_number_var
        FROM building_floors WHERE floor_id = NEW.floor_id;
        
        -- Update floor_number (denormalized)
        NEW.floor_number := floor_number_var;
        
        -- Auto-generate room_number if not provided
        IF NEW.room_number IS NULL OR NEW.room_number = '' THEN
            NEW.room_number := get_next_room_number(NEW.floor_id);
        END IF;
        
        -- Generate full_room_code
        NEW.full_room_code := generate_room_code(
            building_code_var,
            floor_number_var,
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

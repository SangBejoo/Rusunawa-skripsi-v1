# Enhanced Room Management System with Building and Floor Support

## Overview
Enhanced the room management system to include proper building and floor organization with unique room naming. This update addresses the request for better room organization and prevents duplicate room names.

## Key Features Added

### 1. **Building Management** 🏢
- **Buildings Table**: Stores information about each building (Gedung)
- **Building Codes**: Unique identifiers like "GP1", "GL1", "ADM"
- **Gender-based Buildings**: 
  - `GP1`, `GP2`: Gedung Perempuan (Female buildings)
  - `GL1`, `GL2`: Gedung Laki-laki (Male buildings)  
  - `ADM`: Gedung Administrasi (Mixed/Admin building)

### 2. **Floor Management** 🏗️
- **Building Floors Table**: Manages floors within each building
- **Floor Numbers**: 1-10 floors per building
- **Floor Relationships**: Each floor belongs to a specific building

### 3. **Unique Room Naming** ✅
- **Unique Constraint**: Room names cannot be duplicated
- **Auto-generated Room Codes**: Examples:
  - `GP1-201` = Gedung Perempuan 1, Lantai 2, Kamar 01
  - `GL2-305` = Gedung Laki-laki 2, Lantai 3, Kamar 05
  - `ADM-101` = Gedung Administrasi, Lantai 1, Kamar 01

### 4. **Room Organization** 📍
- **Building Assignment**: Each room belongs to a building
- **Floor Assignment**: Each room is on a specific floor
- **Room Numbers**: Standardized numbering (01, 02, 03, etc.)
- **Full Room Codes**: Auto-generated unique identifiers

## Database Changes

### New Tables Created:
```sql
buildings (
    building_id, building_code, building_name, 
    gender_type, total_floors, address, description
)

building_floors (
    floor_id, building_id, floor_number, 
    floor_name, description, total_rooms
)
```

### Enhanced Rooms Table:
```sql
ALTER TABLE rooms ADD COLUMNS:
- building_id (references buildings)
- floor_id (references building_floors) 
- room_number (e.g., "01", "02")
- full_room_code (e.g., "GP1-201")
- floor_number (denormalized for queries)
```

### Unique Constraints Added:
- `UNIQUE(name)` - Prevents duplicate room names
- `UNIQUE(full_room_code)` - Prevents duplicate room codes

## API Enhancements

### New Building Endpoints:
- `GET /v1/buildings` - List all buildings
- `GET /v1/buildings/{building_id}` - Get building details
- `POST /v1/buildings` - Create new building
- `PUT /v1/buildings/{building_id}` - Update building
- `DELETE /v1/buildings/{building_id}` - Delete building
- `GET /v1/buildings/stats` - Building statistics

### New Floor Endpoints:
- `GET /v1/buildings/{building_id}/floors` - Get floors in building
- `GET /v1/floors/{floor_id}` - Get floor details
- `POST /v1/buildings/{building_id}/floors` - Create new floor
- `PUT /v1/floors/{floor_id}` - Update floor
- `DELETE /v1/floors/{floor_id}` - Delete floor

### Enhanced Room Endpoints:
- `POST /v1/rooms/search` - Advanced room search with building/floor filters
- `GET /v1/buildings/{building_id}/rooms` - Get rooms in building
- `GET /v1/floors/{floor_id}/rooms` - Get rooms on floor

## Room Creation Flow

### 1. **Automatic Room Code Generation**
```sql
-- When creating a room:
1. Select building (GP1, GL1, ADM, etc.)
2. Select floor (1, 2, 3, etc.)
3. Room number auto-generated (01, 02, 03, etc.)
4. Full code generated: "GP1-201"
5. Name auto-generated: "Kamar GP1-201"
```

### 2. **Data Validation**
- Room classification must match building gender type
- Floor must belong to the selected building
- Room numbers are unique per floor
- Building constraints prevent invalid assignments

## Sample Room Structure

### Gedung Perempuan 1 (GP1):
```
Lantai 1: GP1-101, GP1-102, GP1-103, GP1-104
Lantai 2: GP1-201, GP1-202, GP1-203, GP1-204  
Lantai 3: GP1-301, GP1-302, GP1-303, GP1-304
Lantai 4: GP1-401, GP1-402, GP1-403, GP1-404
```

### Gedung Laki-laki 1 (GL1):
```
Lantai 1: GL1-101, GL1-102, GL1-103, GL1-104
Lantai 2: GL1-201, GL1-202, GL1-203, GL1-204
Lantai 3: GL1-301, GL1-302, GL1-303, GL1-304
Lantai 4: GL1-401, GL1-402, GL1-403, GL1-404
```

### Gedung Administrasi (ADM):
```
Lantai 1: ADM-RM1 (Ruang Rapat Utama)
Lantai 2: ADM-VIP1 (Ruang VIP Executive)
```

## Views and Statistics

### Enhanced Views Created:
- `v_rooms_enhanced` - Complete room info with building/floor details
- `v_building_stats` - Building occupancy and room statistics  
- `v_floor_stats` - Floor-level room statistics

### Sample Query:
```sql
SELECT 
    building_code as "Gedung",
    floor_number as "Lantai", 
    full_room_code as "Kode Kamar",
    name as "Nama Kamar",
    classification_name as "Tipe",
    capacity as "Kapasitas"
FROM v_rooms_enhanced 
ORDER BY building_code, floor_number, room_number;
```

## Migration and Backward Compatibility

### 1. **Existing Data Migration**
- Existing rooms automatically assigned to appropriate buildings
- Room codes generated for existing rooms
- Duplicate room names resolved with sequence numbers

### 2. **Backward Compatibility**
- All existing APIs continue to work
- Room entity enhanced with new fields (optional)
- Frontend can gradually adopt new building/floor features

## Benefits

### ✅ **Organized Structure**
- Clear building and floor hierarchy
- Realistic room organization
- Easy navigation and management

### ✅ **Unique Naming**
- No more duplicate room names
- Standardized room codes
- Clear room identification

### ✅ **Scalability**
- Easy to add new buildings
- Flexible floor management
- Room capacity planning

### ✅ **Better UI/UX**
- Building-based room browsing
- Floor-level room views
- Enhanced search and filtering

## Next Steps

### 1. **Frontend Integration**
- Update room creation forms to include building/floor selection
- Add building and floor management interfaces
- Implement enhanced room search with filters

### 2. **Backend Implementation**
- Implement new repository methods for building/floor operations
- Update room service to handle building/floor relationships
- Add validation logic for room assignments

### 3. **Testing**
- Test room creation with building/floor assignments
- Verify unique naming constraints
- Test migration of existing room data

This enhancement provides a much more organized and realistic room management system that matches the actual physical structure of the rusunawa buildings! 🏢✨

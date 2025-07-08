# Room Capacity Implementation - Fixed to 4 Maximum

## Summary
Updated all components to enforce a maximum capacity of 4 people per room, with automatic default to 4 for new rooms.

## Changes Made

### 1. Frontend Components

#### ModernRoomCreateModal.jsx
- **Default Capacity**: Changed from 1 to 4 people
- **Maximum Capacity**: Set to 4 people (down from 10)
- **Helper Text**: Added "Maximum 4 people per room" message
- **Form Validation**: NumberInput enforces min=1, max=4

#### ModernRoomDetailModal.jsx  
- **Edit Mode**: Maximum capacity set to 4 people
- **Default Fallback**: If empty, defaults to 4
- **Helper Text**: Added "Max 4 people" indicator
- **Validation**: Same 1-4 range enforcement

### 2. Backend Validation

#### room_handler.go
- **CreateRoom**: Added capacity validation (1-4 people)
- **UpdateRoom**: Added capacity validation (1-4 people)
- **Error Messages**: Clear validation error messages
- **Early Validation**: Checks happen before processing

```go
// Validate capacity (1-4 people per room)
if req.Capacity < 1 || req.Capacity > 4 {
    return nil, status.Errorf(codes.InvalidArgument, "Room capacity must be between 1 and 4 people")
}
```

### 3. Database Schema

#### OPTIMIZED_SCHEMA.sql
- **Column Constraint**: Added CHECK constraint for capacity (1-4)
- **Default Value**: Capacity defaults to 4
- **Trigger Function**: Enhanced validation for capacity range
- **Meeting Room Exception**: Meeting rooms still have NULL capacity

```sql
capacity INTEGER DEFAULT 4 CHECK (capacity >= 1 AND capacity <= 4)
```

#### Database Trigger
- **Range Validation**: Enforces 1-4 capacity at database level
- **Exception Handling**: Raises clear error messages
- **Meeting Room Logic**: Special handling for meeting rooms (NULL capacity)

### 4. Multi-Layer Validation

#### Frontend Validation
- ✅ **Input Control**: NumberInput prevents invalid values
- ✅ **Visual Feedback**: Stepper controls respect min/max
- ✅ **User Experience**: Clear capacity limits displayed

#### Backend Validation  
- ✅ **API Layer**: Validates requests before processing
- ✅ **Business Logic**: Enforces rules in application layer
- ✅ **Error Handling**: Returns meaningful error messages

#### Database Validation
- ✅ **Data Integrity**: CHECK constraint at column level
- ✅ **Trigger Validation**: Function-based validation with exceptions
- ✅ **Constraint Enforcement**: Prevents invalid data at storage level

## Implementation Details

### Capacity Rules
1. **Regular Rooms**: 1-4 people (default 4)
2. **Meeting Rooms**: NULL capacity (special case)
3. **Validation**: Multi-layer enforcement
4. **User Experience**: Clear limits and feedback

### Error Handling
- **Frontend**: Prevents invalid input with UI controls
- **Backend**: Returns structured error responses
- **Database**: Raises constraint violation exceptions
- **Messages**: User-friendly error descriptions

### Default Behavior
- **New Rooms**: Automatically set to 4 people
- **Form Reset**: Returns to 4 people capacity
- **Empty Values**: Fall back to 4 people
- **Meeting Rooms**: Special handling for NULL capacity

## Testing Scenarios

### Valid Cases ✅
- Create room with capacity 1: ✅ Allowed
- Create room with capacity 2: ✅ Allowed  
- Create room with capacity 3: ✅ Allowed
- Create room with capacity 4: ✅ Allowed (default)
- Update existing room capacity within 1-4: ✅ Allowed

### Invalid Cases ❌
- Create room with capacity 0: ❌ Rejected (frontend + backend + DB)
- Create room with capacity 5: ❌ Rejected (frontend + backend + DB)
- Update room to capacity >4: ❌ Rejected (all layers)
- Negative capacity: ❌ Rejected (all layers)

### Special Cases
- Meeting room capacity: NULL (handled by trigger)
- Form without capacity: Defaults to 4
- Invalid capacity input: Blocked by NumberInput

## Rationale

### Why Maximum 4?
1. **Dormitory Standards**: Typical dormitory room size
2. **Safety Regulations**: Fire safety and emergency evacuation
3. **Comfort Standards**: Adequate living space per person
4. **Management Efficiency**: Easier to manage smaller groups
5. **Infrastructure Limits**: Utilities and facilities designed for 4

### Benefits
- **Consistent Standards**: All rooms follow same capacity rules
- **Clear Expectations**: Users know the limits upfront
- **Data Integrity**: No invalid capacity values in system
- **Operational Efficiency**: Standardized room management

## Files Modified
```
web/src/user/components/modals/ModernRoomCreateModal.jsx
web/src/user/components/modals/ModernRoomDetailModal.jsx
internal/handler/room/room_handler.go
migration/db/script/OPTIMIZED_SCHEMA.sql
```

The capacity limitation is now enforced across all layers (frontend, backend, database) ensuring data integrity and consistent user experience. All rooms default to 4 people with a maximum of 4 people allowed.

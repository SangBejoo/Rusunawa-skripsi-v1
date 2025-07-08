# Document Verification for Booking System

## Overview
The booking system now requires document verification before tenants can book rooms. This ensures security and compliance by validating tenant identity through approved documents.

## Flow Requirements
1. **Upload Documents** → 2. **Wait for Approval** → 3. **Start Booking**

## Implementation Details

### Document Verification Process
1. Tenant uploads documents (KTP, Student ID, etc.)
2. Documents go to "pending" status
3. Admin reviews and approves/rejects documents
4. Only tenants with at least one approved document can book rooms

### API Endpoints Used
- `GET /v1/tenants/{tenantId}/documents` - Get tenant's documents with approval status
- `GET /v1/documents/all` - Get all documents (admin view)

### Document Status Types
- `pending` - Awaiting admin approval
- `approved` - Verified and accepted
- `rejected` - Needs re-upload/correction

### Frontend Components

#### 1. DocumentVerificationGuard
Location: `web/src/tenant/components/verification/DocumentVerificationGuard.jsx`
- Wraps booking pages to prevent access without verified documents
- Shows verification status and guides users through process
- Displays progress bar and document breakdown

#### 2. DocumentVerificationButton  
Location: `web/src/tenant/components/verification/DocumentVerificationButton.jsx`
- Replaces regular booking buttons
- Shows appropriate state based on verification status
- Provides tooltips with next steps

#### 3. useDocumentVerification Hook
Location: `web/src/tenant/hooks/useDocumentVerification.js`
- Custom hook for checking document verification status
- Returns verification state and helper functions
- Automatically refreshes when documents change

### Pages Updated

#### Booking Pages (Protected)
- `DynamicRoomBooking.jsx` - Wrapped with DocumentVerificationGuard
- `BookRoom.jsx` - Wrapped with DocumentVerificationGuard

#### Room Detail Page
- `RoomDetail.jsx` - Uses DocumentVerificationButton for booking button

#### Documents Page
- `Documents.jsx` - Shows booking eligibility banner

### Routes Protected
All booking routes require document verification:
- `/tenant/rooms/:roomId/book`
- `/tenant/rooms/:roomId/book-legacy`

### User Experience

#### If No Documents Uploaded
- User sees "Upload Documents" button
- Cannot access booking pages
- Guided to upload page

#### If Documents Pending
- User sees "Pending Approval" status
- Cannot book until approved
- Shows progress and estimated wait time

#### If Documents Rejected
- User sees "Fix Documents" status
- Must re-upload corrected documents
- Clear explanation of rejection reason

#### If Documents Approved
- User can book normally
- No restrictions on booking flow
- Success message confirms eligibility

### Verification Logic
```javascript
const canBook = documents.length > 0 && 
                documents.every(doc => doc.status === 'approved') &&
                !documents.some(doc => doc.status === 'rejected');
```

### Integration Points

#### With Existing Auth
- Works with existing tenant authentication
- Checks verification status on protected routes
- Seamless integration with login/logout

#### With Booking System
- No changes to booking API
- Verification happens at UI level
- Backend booking flow unchanged

#### With Document Management
- Uses existing document upload/management
- Leverages existing admin approval workflow
- No additional API endpoints needed

### Error Handling
- Graceful fallback if verification service fails
- Clear error messages for users
- Admin notification for system issues

### Performance Considerations
- Document verification status cached per session
- Efficient API calls using existing endpoints
- Lazy loading of verification status

### Future Enhancements
- Email notifications for document approval/rejection
- Document expiration tracking
- Multi-step verification for different room types
- Integration with external verification services

## Testing Scenarios

### Test Case 1: New User
1. Register new tenant account
2. Try to book room → Blocked with upload prompt
3. Upload document → Status shows pending
4. Admin approves → Can now book
5. Booking flow works normally

### Test Case 2: Rejected Documents
1. User has rejected document
2. Try to book → Blocked with fix prompt
3. Re-upload document → Status shows pending
4. Admin approves → Can book

### Test Case 3: Multiple Documents
1. User uploads multiple documents
2. Some approved, some pending
3. Cannot book until all approved
4. Progress bar shows verification status

### Test Case 4: API Failures
1. Document service down
2. Graceful error handling
3. Clear user messaging
4. Admin notification

## Configuration
No additional configuration required. The system uses existing:
- Document upload endpoints
- Admin approval workflow
- Tenant authentication system
- Booking permission structure

# 🧪 Frontend Booking Linkage Test Checklist

## Pre-test Setup ✅
- [x] Backend running on localhost:8001 
- [x] Frontend running with `npm start`
- [x] Test tenant (ID: 2, Marina) has active booking (ID: 1, Room Melati)

## Test Scenarios to Verify

### 1. 🔗 **Issue Reporting WITH Booking Linkage**
**Steps:**
1. Navigate to tenant login page
2. Login as Marina (ayub22@gmail.com)
3. Go to "Report Issue" page
4. Verify booking selection UI appears
5. Confirm Booking #1 (Room Melati) is listed and auto-selected
6. Fill out issue form:
   - Title: "Frontend Test - AC not working"
   - Description: "Air conditioning unit not cooling properly"
   - Category: "Air Conditioning/Heating"
   - Priority: "Medium"
7. Submit the issue
8. Check browser network tab for API payload
9. Verify success message mentions booking linkage

**Expected Results:**
- [ ] Booking selection UI shows active booking
- [ ] Booking #1 is automatically selected
- [ ] API payload includes `bookingId: 1`
- [ ] Success message mentions booking linkage
- [ ] Issue appears in tenant's issue list
- [ ] Console logs show correct booking extraction

### 2. 🚫 **Issue Reporting WITHOUT Booking Linkage**
**Steps:**
1. On same Report Issue page
2. Select "Report without booking link" option
3. Fill out different issue:
   - Title: "Frontend Test - General noise complaint"
   - Description: "Loud music from neighboring room"
   - Category: "Other"
   - Priority: "Low"
4. Submit the issue
5. Check API payload

**Expected Results:**
- [ ] "No booking link" option is selectable
- [ ] API payload shows `bookingId: null` or `bookingId: 0`
- [ ] Success message doesn't mention booking
- [ ] Issue created without booking reference

### 3. 🔍 **Debug Console Verification**
**Check browser console for:**
- [ ] "=== ISSUE SUBMISSION DEBUG ===" logs
- [ ] Booking object structure logged correctly
- [ ] Extracted booking ID matches expected value
- [ ] No JavaScript errors during submission

### 4. 📊 **Backend Data Verification**
**After frontend tests, check backend data:**
```powershell
# Get recent issues to verify booking linkage
$issues = Invoke-RestMethod -Uri "http://localhost:8001/v1/issues" -Method GET
$issues.issues | Where-Object {$_.description -like "*Frontend Test*"} | Select-Object issueId, bookingId, description
```

**Expected Results:**
- [ ] "AC not working" issue has `bookingId: 1`
- [ ] "Noise complaint" issue has `bookingId: 0` or null

## 🐛 Debug Areas to Watch

### Frontend Debug Points:
1. **Booking Loading**: Check `loadActiveBookings()` function logs
2. **Booking Selection**: Verify `handleBookingSelection()` works
3. **Form Submission**: Check `issueData.bookingId` value in logs
4. **API Request**: Network tab should show correct payload

### Common Issues to Look For:
- [ ] Booking not loading due to auth issues
- [ ] Booking object structure mismatch (bookingId vs booking_id)
- [ ] Form submission not including booking ID
- [ ] API endpoint returning wrong response

## 🎉 Success Criteria
- ✅ Both scenarios work as expected
- ✅ Correct booking linkage in database
- ✅ UI provides clear feedback to user
- ✅ No console errors
- ✅ Backend logs show proper booking ID handling

---

## 📝 Test Results Log
**Date:** June 25, 2025  
**Tester:** Assistant + User  
**Environment:** localhost:3000 (frontend) + localhost:8001 (backend)

### Test 1 Results: _______________
### Test 2 Results: _______________
### Debug Findings: _______________
### Overall Status: _______________

/**
 * Utility functions for working with booking data
 */

// Safely format a date to ISO string
export const safeFormatDate = (date) => {
  if (!date) return null;
  
  try {
    // Handle various date formats
    const dateObj = date instanceof Date ? date : new Date(date);
    
    // Check if the date is valid
    if (isNaN(dateObj.getTime())) {
      console.error('Invalid date:', date);
      return null;
    }
    
    return dateObj.toISOString();
  } catch (error) {
    console.error('Error formatting date:', error);
    return null;
  }
};

// Create a booking payload with safe date handling
export const createBookingPayload = (tenantId, roomId, startDate, endDate) => {
  // Validate required fields
  if (!tenantId) {
    throw new Error('Tenant ID is required');
  }
  
  if (!roomId) {
    throw new Error('Room ID is required');
  }
  
  // Safely format dates
  const formattedStartDate = safeFormatDate(startDate);
  const formattedEndDate = safeFormatDate(endDate);
  
  // Validate dates
  if (!formattedStartDate) {
    throw new Error('Valid check-in date is required');
  }
  
  if (!formattedEndDate) {
    throw new Error('Valid check-out date is required');
  }
  
  return {
    tenant_id: tenantId,
    room_id: parseInt(roomId, 10),
    start_date: formattedStartDate,
    end_date: formattedEndDate
  };
};

// Check if a booking ID is valid
export const isValidBookingId = (bookingId) => {
  if (!bookingId) {
    console.warn(`isValidBookingId: Failed - bookingId is falsy:`, bookingId);
    return false;
  }
  if (bookingId === 'undefined') {
    console.warn(`isValidBookingId: Failed - bookingId is string "undefined":`, bookingId);
    return false;
  }
  if (bookingId === 'null') {
    console.warn(`isValidBookingId: Failed - bookingId is string "null":`, bookingId);
    return false;
  }
  
  const numId = parseInt(bookingId, 10);
  if (isNaN(numId)) {
    console.warn(`isValidBookingId: Failed - bookingId "${bookingId}" is NaN after parseInt.`);
    return false;
  }
  if (numId <= 0) {
    console.warn(`isValidBookingId: Failed - bookingId ${numId} is not a positive integer.`);
    return false;
  }
  
  return true;
};

// Validate date selection for booking
export const validateDateRange = (startDate, endDate) => {
  const errors = {};
  
  if (!startDate) {
    errors.startDate = 'Check-in date is required';
  }
  
  if (!endDate) {
    errors.endDate = 'Check-out date is required';
  }
  
  if (startDate && endDate) {
    const start = new Date(startDate);
    const end = new Date(endDate);
    
    if (isNaN(start.getTime())) {
      errors.startDate = 'Invalid check-in date';
    }
    
    if (isNaN(end.getTime())) {
      errors.endDate = 'Invalid check-out date';
    }
    
    if (!errors.startDate && !errors.endDate) {
      if (start >= end) {
        errors.endDate = 'Check-out date must be after check-in date';
      }
      
      const today = new Date();
      today.setHours(0, 0, 0, 0);
      
      if (start < today) {
        errors.startDate = 'Check-in date cannot be in the past';
      }
    }
  }
  
  return errors;
};

// Generate a safe booking URL
export const getBookingDetailUrl = (bookingId, isAdmin = false) => {
  if (!isValidBookingId(bookingId)) {
    console.error('Invalid booking ID encountered for URL generation:', bookingId);
    // Default to the list page if ID is invalid
    return isAdmin ? '/admin/bookings' : '/tenant/bookings';
  }
  
  const baseUrl = isAdmin ? '/admin/bookings/' : '/tenant/bookings/';
  return `${baseUrl}${bookingId}`;
};

// Format a booking API response for better error handling
export const formatBookingResponse = (response) => {
  if (!response) {
    throw new Error('Empty response received from server');
  }

  // Check for a status object within the response
  if (response.status && typeof response.status === 'object') {
    if (response.status.status !== 'success') {
      throw new Error(response.status.message || 'Booking request failed with unspecified error');
    }
  } else if (response.status && typeof response.status === 'string' && response.status !== 'success') {
    // Handle cases where status might be a simple string
     throw new Error(response.message || 'Booking request failed');
  }


  if (!response.booking && !response.bookings && !response.approval && !response.invoice && !response.receipt_url) {
    // If it's not a list and doesn't have a primary entity, it might be an issue
    // Allow responses that might not have a 'booking' field, e.g., list responses or simple status updates
    // But if it's expected to have a single booking and doesn't, that's an issue.
    // This check might need to be more context-aware depending on the service call.
    // For now, we'll be a bit lenient if a status success was already confirmed.
  }

  return response;
};

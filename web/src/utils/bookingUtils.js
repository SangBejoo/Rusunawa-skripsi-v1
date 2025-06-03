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

/**
 * Formats API booking response to ensure consistent structure
 * @param {Object} response - API response data
 * @returns {Object} Formatted booking response
 */
export const formatBookingResponse = (response) => {
  if (!response) {
    console.error('Empty booking response');
    return response;
  }

  // Log received response for debugging
  console.log('formatBookingResponse: Processing response:', JSON.stringify(response, null, 2));
  
  // Handle different response structures
  let formattedResponse = { ...response };
  
  // If response has a 'booking' field, use that directly
  if (response.booking) {
    const booking = { ...response.booking };
    
    // Format dates
    if (booking.startDate) booking.startDate = safeFormatDate(booking.startDate);
    if (booking.endDate) booking.endDate = safeFormatDate(booking.endDate);
    if (booking.createdAt) booking.createdAt = safeFormatDate(booking.createdAt);
    if (booking.updatedAt) booking.updatedAt = safeFormatDate(booking.updatedAt);
    
    // Ensure proper ID fields
    if (!booking.bookingId && booking.id) {
      booking.bookingId = booking.id;
    }
    
    // Process room data if available
    if (booking.room) {
      if (!booking.room.roomId && booking.room.id) {
        booking.room.roomId = booking.room.id;
      }
      
      // Ensure classification and rentalType are objects
      if (typeof booking.room.classification === 'string') {
        booking.room.classification = {
          name: booking.room.classification,
          classificationId: booking.room.classificationId || 0
        };
      } else if (!booking.room.classification) {
        booking.room.classification = {
          name: 'unknown',
          classificationId: booking.room.classificationId || 0
        };
      }
      
      if (typeof booking.room.rentalType === 'string') {
        booking.room.rentalType = {
          name: booking.room.rentalType,
          rentalTypeId: booking.room.rentalTypeId || 0
        };
      } else if (!booking.room.rentalType) {
        booking.room.rentalType = {
          name: 'unknown',
          rentalTypeId: booking.room.rentalTypeId || 0
        };
      }
      
      // Ensure room has amenities array
      if (!booking.room.amenities) {
        booking.room.amenities = [];
      }
      
      // Format room dates
      if (booking.room.createdAt) booking.room.createdAt = safeFormatDate(booking.room.createdAt);
      if (booking.room.updatedAt) booking.room.updatedAt = safeFormatDate(booking.room.updatedAt);
    }
    
    // Process tenant data if available
    if (booking.tenant) {
      console.log('Processing tenant data for single booking:', JSON.stringify(booking.tenant, null, 2));
      
      // Ensure proper tenant ID
      if (!booking.tenant.tenantId && booking.tenant.id) {
        booking.tenant.tenantId = booking.tenant.id;
      } else if (!booking.tenant.tenantId && booking.tenant.tenant_id) {
        booking.tenant.tenantId = booking.tenant.tenant_id;
      }
      
      // Map the user's fullName to tenant.name with enhanced fallback logic
      if (booking.tenant.user && booking.tenant.user.fullName) {
        console.log('Using tenant.user.fullName:', booking.tenant.user.fullName);
        booking.tenant.name = booking.tenant.user.fullName;
      } else if (booking.tenant.full_name) {
        console.log('Using tenant.full_name:', booking.tenant.full_name);
        booking.tenant.name = booking.tenant.full_name;
      } else if (booking.tenant.name) {
        console.log('Tenant already has name:', booking.tenant.name);
        // Name already exists, keep it
      } else {
        // Last resort - try to find any name-like field or set to a default
        console.warn('No tenant name found, searching alternative fields');
        const nameFields = ['displayName', 'username', 'firstName', 'lastName'];
        let nameFound = false;
        
        for (const field of nameFields) {
          if (booking.tenant[field]) {
            booking.tenant.name = booking.tenant[field];
            console.log(`Using tenant.${field} as name:`, booking.tenant[field]);
            nameFound = true;
            break;
          }
        }
        
        if (!nameFound && booking.tenant.user) {
          // Try the same fields in the user object
          for (const field of nameFields) {
            if (booking.tenant.user[field]) {
              booking.tenant.name = booking.tenant.user[field];
              console.log(`Using tenant.user.${field} as name:`, booking.tenant.user[field]);
              nameFound = true;
              break;
            }
          }
        }
        
        if (!nameFound) {
          console.warn('Setting default tenant name to "Tenant #" + tenantId');
          booking.tenant.name = `Tenant #${booking.tenant.tenantId || 'Unknown'}`;
        }
      }
      
      // Add tenant's email with enhanced fallback logic
      if (booking.tenant.user && booking.tenant.user.email) {
        booking.tenant.email = booking.tenant.user.email;
      } else if (!booking.tenant.email && booking.tenant.user_email) {
        booking.tenant.email = booking.tenant.user_email;
      }
      
      console.log('Final tenant name set to:', booking.tenant.name);
      
      // Ensure user object exists
      if (!booking.tenant.user) {
        booking.tenant.user = {
          userId: booking.tenant.userId || 0,
          fullName: booking.tenant.name || 'Unknown',
          email: booking.tenant.email || '',
          roleId: booking.tenant.roleId || 0,
          role: {
            roleId: booking.tenant.roleId || 0,
            name: booking.tenant.roleName || 'user'
          }
        };
      } else {
        // Ensure user fields are properly named
        if (!booking.tenant.user.userId && booking.tenant.user.id) {
          booking.tenant.user.userId = booking.tenant.user.id;
        }
        
        if (!booking.tenant.user.fullName && booking.tenant.user.name) {
          booking.tenant.user.fullName = booking.tenant.user.name;
        }
        
        if (!booking.tenant.user.role) {
          booking.tenant.user.role = {
            roleId: booking.tenant.user.roleId || 0,
            name: booking.tenant.user.roleName || 'user'
          };
        }
      }
      
      // Ensure tenant type object exists
      if (!booking.tenant.tenantType) {
        booking.tenant.tenantType = {
          typeId: booking.tenant.typeId || 1,
          name: booking.tenant.type || 'unknown'
        };
      }
      
      // Format tenant dates
      if (booking.tenant.createdAt) booking.tenant.createdAt = safeFormatDate(booking.tenant.createdAt);
      if (booking.tenant.updatedAt) booking.tenant.updatedAt = safeFormatDate(booking.tenant.updatedAt);
      
      // Format user dates if they exist
      if (booking.tenant.user) {
        if (booking.tenant.user.createdAt) booking.tenant.user.createdAt = safeFormatDate(booking.tenant.user.createdAt);
        if (booking.tenant.user.updatedAt) booking.tenant.user.updatedAt = safeFormatDate(booking.tenant.user.updatedAt);
      }
    }
    
    // Ensure approvals array exists and is formatted
    if (!booking.approvals) {
      booking.approvals = [];
    } else {
      booking.approvals = booking.approvals.map(approval => {
        // Format approval dates
        if (approval.actedAt) approval.actedAt = safeFormatDate(approval.actedAt);
        
        // Ensure approval ID fields
        if (!approval.approvalId && approval.id) {
          approval.approvalId = approval.id;
        }
        
        // Format approver if available
        if (approval.approver) {
          if (!approval.approver.userId && approval.approver.id) {
            approval.approver.userId = approval.approver.id;
          }
          
          if (!approval.approver.fullName && approval.approver.name) {
            approval.approver.fullName = approval.approver.name;
          }
          
          if (!approval.approver.role) {
            approval.approver.role = {
              roleId: approval.approver.roleId || 0,
              name: approval.approver.roleName || approval.approver.role || 'user'
            };
          }
          
          // Format approver dates
          if (approval.approver.createdAt) approval.approver.createdAt = safeFormatDate(approval.approver.createdAt);
          if (approval.approver.updatedAt) approval.approver.updatedAt = safeFormatDate(approval.approver.updatedAt);
        }
        
        return approval;
      });
    }
    
    // Update booking in response
    formattedResponse.booking = booking;
  } else if (Array.isArray(response.bookings)) {
    // Handle array of bookings (list view)
    const formattedBookings = response.bookings.map(booking => {
      // Apply same formatting as above for each booking
      const formattedBooking = { ...booking };
      
      // Format dates
      if (formattedBooking.startDate) formattedBooking.startDate = safeFormatDate(formattedBooking.startDate);
      if (formattedBooking.endDate) formattedBooking.endDate = safeFormatDate(formattedBooking.endDate);
      if (formattedBooking.createdAt) formattedBooking.createdAt = safeFormatDate(formattedBooking.createdAt);
      if (formattedBooking.updatedAt) formattedBooking.updatedAt = safeFormatDate(formattedBooking.updatedAt);
      
      // Ensure bookingId exists
      if (!formattedBooking.bookingId && formattedBooking.id) {
        formattedBooking.bookingId = formattedBooking.id;
      }
      
      // Map tenant name and email for list views as well
      if (formattedBooking.tenant) {
        console.log('Processing tenant data:', JSON.stringify(formattedBooking.tenant, null, 2));
        
        // Set tenant name from multiple possible sources in order of preference
        if (formattedBooking.tenant.user && formattedBooking.tenant.user.fullName) {
          console.log('Using tenant.user.fullName:', formattedBooking.tenant.user.fullName);
          formattedBooking.tenant.name = formattedBooking.tenant.user.fullName;
        } else if (formattedBooking.tenant.full_name) {
          console.log('Using tenant.full_name:', formattedBooking.tenant.full_name);
          formattedBooking.tenant.name = formattedBooking.tenant.full_name;
        } else if (formattedBooking.tenant.name) {
          console.log('Tenant already has name:', formattedBooking.tenant.name);
          // Name already exists, keep it
        } else {
          // Last resort - try to find any name-like field or set to a default
          console.warn('No tenant name found, searching alternative fields');
          const nameFields = ['displayName', 'username', 'firstName', 'lastName'];
          let nameFound = false;
          
          for (const field of nameFields) {
            if (formattedBooking.tenant[field]) {
              formattedBooking.tenant.name = formattedBooking.tenant[field];
              console.log(`Using tenant.${field} as name:`, formattedBooking.tenant[field]);
              nameFound = true;
              break;
            }
          }
          
          if (!nameFound && formattedBooking.tenant.user) {
            // Try the same fields in the user object
            for (const field of nameFields) {
              if (formattedBooking.tenant.user[field]) {
                formattedBooking.tenant.name = formattedBooking.tenant.user[field];
                console.log(`Using tenant.user.${field} as name:`, formattedBooking.tenant.user[field]);
                nameFound = true;
                break;
              }
            }
          }
          
          if (!nameFound) {
            console.warn('Setting default tenant name to "Tenant #" + tenantId');
            formattedBooking.tenant.name = `Tenant #${formattedBooking.tenant.tenantId || 'Unknown'}`;
          }
        }
        
        // Set tenant email similarly
        if (formattedBooking.tenant.user && formattedBooking.tenant.user.email) {
          formattedBooking.tenant.email = formattedBooking.tenant.user.email;
        } else if (!formattedBooking.tenant.email && formattedBooking.tenant.user_email) {
          formattedBooking.tenant.email = formattedBooking.tenant.user_email;
        }
        
        console.log('Final tenant name set to:', formattedBooking.tenant.name);
      } else {
        console.warn('No tenant data found for booking:', formattedBooking.bookingId || 'unknown ID');
      }
      
      return formattedBooking;
    });
    
    formattedResponse.bookings = formattedBookings;
  }
  
  return formattedResponse;
};

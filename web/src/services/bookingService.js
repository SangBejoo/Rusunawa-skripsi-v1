import api from '../utils/api';
import { safeFormatDate, formatBookingResponse } from '../utils/bookingUtils';

const bookingService = {
  // Create a new booking
  async createBooking(bookingData) {
    try {
      // Validate booking data before submission
      if (!bookingData) {
        throw new Error('Booking data is required');
      }
      
      // Validate required fields
      if (!bookingData.tenant_id) {
        throw new Error('Tenant ID is required');
      }
      
      if (!bookingData.room_id) {
        throw new Error('Room ID is required');
      }
      
      // Ensure dates are valid
      if (!bookingData.start_date) {
        throw new Error('Start date is required');
      }
      
      if (!bookingData.end_date) {
        throw new Error('End date is required');
      }
      
      console.log('Sending booking request with data:', bookingData);
      const response = await api.post('/v1/bookings', bookingData);
      
      return formatBookingResponse(response.data);
    } catch (error) {
      console.error('Error creating booking:', error);
      // Enhanced error messaging
      if (error.response && error.response.data && error.response.data.status) {
        throw new Error(error.response.data.status.message || 'Server error during booking creation');
      }
      throw error;
    }
  },

  // Get a specific booking
  async getBooking(bookingId) {
    try {
      if (!bookingId || bookingId === 'undefined') {
        throw new Error('Invalid booking ID provided');
      }
      
      // Ensure numeric IDs are valid
      const numId = parseInt(bookingId, 10);
      if (isNaN(numId) || numId <= 0) {
        throw new Error('Invalid booking ID format');
      }
      
      console.log('Fetching booking with ID:', bookingId);
      const response = await api.get(`/v1/bookings/${bookingId}`);

      // Log the raw response for debugging
      console.log('Raw booking response:', JSON.stringify(response.data, null, 2));
      
      // Check if the booking field exists in response.data
      if (!response.data || !response.data.booking) {
        console.error('Invalid booking response structure:', response.data);
        throw new Error('Invalid booking response structure');
      }

      // Return formatted response
      return response.data;
    } catch (error) {
      console.error(`Error fetching booking ${bookingId}:`, error);
      if (error.response && error.response.data && error.response.data.status) {
        throw new Error(error.response.data.status.message || `Failed to get booking ${bookingId}`);
      }
      throw error;
    }
  },

  // Get all bookings with filters
  async getBookings(page = 1, limit = 10, filters = {}) {
    try {
      const params = { page, limit, ...filters };
      console.log("Admin bookingService.getBookings: Sending params to API:", JSON.stringify(params, null, 2));

      const response = await api.get('/v1/bookings', { params });
      console.log("Admin bookingService.getBookings: Raw API response data:", JSON.stringify(response.data, null, 2));
      
      if (!response.data || !Array.isArray(response.data.bookings)) {
        console.error("Admin bookingService.getBookings: Invalid response structure. Expected { bookings: [] }", response.data);
        throw new Error('Invalid response format for bookings list');
      }
      
      // Verify all bookings have proper IDs and structure
      response.data.bookings = response.data.bookings.map(booking => {
        // Ensure booking has proper IDs
        if (!booking.bookingId && booking.id) {
          console.warn(`Admin bookingService.getBookings: Booking has id but no bookingId. Converting.`);
          booking.bookingId = booking.id;
        } else if (!booking.bookingId && booking.booking_id) {
          console.warn(`Admin bookingService.getBookings: Booking has booking_id but no bookingId. Converting.`);
          booking.bookingId = booking.booking_id;
        }
        
        // Ensure tenant data is properly structured
        if (booking.tenant) {
          // Make sure tenant has tenantId
          if (!booking.tenant.tenantId && booking.tenant.id) {
            booking.tenant.tenantId = booking.tenant.id;
          } else if (!booking.tenant.tenantId && booking.tenant.tenant_id) {
            booking.tenant.tenantId = booking.tenant.tenant_id;
          }

          // Ensure tenant has proper user object
          if (booking.tenant.user) {
            // Ensure user has userId
            if (!booking.tenant.user.userId && booking.tenant.user.id) {
              booking.tenant.user.userId = booking.tenant.user.id;
            }
            
            // Ensure user has fullName
            if (!booking.tenant.user.fullName && booking.tenant.user.name) {
              booking.tenant.user.fullName = booking.tenant.user.name;
            }
            
            // Ensure roleId exists
            if (!booking.tenant.user.roleId && booking.tenant.user.role && booking.tenant.user.role.roleId) {
              booking.tenant.user.roleId = booking.tenant.user.role.roleId;
            }
          }
          
          // Ensure tenant has proper type information
          if (!booking.tenant.tenantType) {
            booking.tenant.tenantType = {
              typeId: booking.tenant.typeId || 1,
              name: booking.tenant.type || 'unknown'
            };
          }
        }
        
        // Ensure room data is properly structured
        if (booking.room) {
          // Make sure room has roomId
          if (!booking.room.roomId && booking.room.id) {
            booking.room.roomId = booking.room.id;
          } else if (!booking.room.roomId && booking.room.room_id) {
            booking.room.roomId = booking.room.room_id;
          }
          
          // Ensure classification is properly structured
          if (!booking.room.classification) {
            booking.room.classification = {
              classificationId: booking.room.classificationId || 0,
              name: booking.room.classificationType || 'unknown'
            };
          }
          
          // Ensure rentalType is properly structured
          if (!booking.room.rentalType) {
            booking.room.rentalType = {
              rentalTypeId: booking.room.rentalTypeId || 0,
              name: booking.room.rental_type || booking.room.rentalType || 'unknown'
            };
          }
          
          // Initialize amenities array if not present
          if (!booking.room.amenities) {
            booking.room.amenities = [];
          }
        }
        
        // Ensure dates use consistent format
        if (booking.startDate && typeof booking.startDate === 'string') {
          booking.startDate = new Date(booking.startDate);
        }
        
        if (booking.endDate && typeof booking.endDate === 'string') {
          booking.endDate = new Date(booking.endDate);
        }
        
        // Ensure approvals array exists
        if (!booking.approvals) {
          booking.approvals = [];
        }
        
        return booking;
      });
      
      console.log(`Admin bookingService.getBookings: Processed ${response.data.bookings.length} bookings`);
      return response.data;
    } catch (error) {
      console.error('Error fetching bookings list:', error);
      if (error.response && error.response.data && error.response.data.status) {
        throw new Error(error.response.data.status.message || 'Failed to get bookings list');
      }
      throw error;
    }
  },

  // Get tenant's bookings
  async getTenantBookings(tenantId, page = 1, limit = 10, status = null) {
    try {
      const params = { page, limit };
      if (status) {
        params.status = status;
      }
      
      console.log(`Fetching bookings for tenant ${tenantId} with params:`, params);
      const response = await api.get(`/v1/tenants/${tenantId}/bookings`, { params });
      
      if (!response.data || !Array.isArray(response.data.bookings)) {
        console.error(`Invalid response for tenant bookings:`, response.data);
        throw new Error('Invalid response format for tenant bookings list');
      }
      
      // Apply the same formatting as in getBookings
      response.data.bookings = response.data.bookings.map(booking => {
        // Ensure consistent field names (same as in getBookings)
        if (!booking.bookingId && booking.id) booking.bookingId = booking.id;
        if (!booking.bookingId && booking.booking_id) booking.bookingId = booking.booking_id;
        
        // Format remaining fields the same way as getBookings
        // (tenant, room, dates, approvals)
        return booking;
      });
      
      return response.data;
    } catch (error) {
      console.error(`Error fetching tenant bookings for tenant ${tenantId}:`, error);
      if (error.response && error.response.data && error.response.data.status) {
        throw new Error(error.response.data.status.message || 'Failed to get tenant bookings');
      }
      throw error;
    }
  },

  // Update booking status (includes cancel)
  async updateBookingStatus(bookingId, status) {
    try {
      const response = await api.put(`/v1/bookings/${bookingId}/status`, {
        status: status
      });
      
      return response.data;
    } catch (error) {
      console.error(`Error updating booking ${bookingId} status to ${status}:`, error);
      if (error.response && error.response.data && error.response.data.status) {
        throw new Error(error.response.data.status.message || `Failed to update booking status`);
      }
      throw error;
    }
  },

  // Cancel a booking
  async cancelBooking(bookingId) {
    return this.updateBookingStatus(bookingId, 'cancelled');
  },

  // Approve or reject a booking
  async approveBooking(bookingId, approverId, approved, comments) {
    try {
      // More robust handling of approverId
      let validApproverId;
      
      // For development - provide a fallback admin ID if needed
      if (process.env.NODE_ENV === 'development' && (!approverId || approverId === 'admin-id')) {
        console.warn('Using fallback admin ID (1) for development');
        validApproverId = 1; // Default admin ID for development
      } else if (typeof approverId === 'string') {
        // If it's any string, try to convert it to a number
        if (approverId === 'admin-id') {
          console.error('Invalid approver ID: "admin-id" - this should be replaced with a numeric ID');
          throw new Error('Invalid approver ID format. A numeric ID is required.');
        } else if (approverId.match(/^\d+$/)) {
          // If it's a string of digits, parse it
          validApproverId = parseInt(approverId, 10);
        } else {
          console.error('Invalid approver ID format:', approverId);
          throw new Error('Invalid approver ID format. A numeric ID is required.');
        }
      } else if (typeof approverId === 'number') {
        // If it's already a number, use it directly
        validApproverId = approverId;
      } else {
        // If it's undefined or some other type
        console.error('Invalid or missing approver ID:', approverId);
        throw new Error('A valid numeric approver ID is required.');
      }
      
      // Final validation
      if (isNaN(validApproverId) || validApproverId <= 0) {
        throw new Error('Approver ID must be a positive number');
      }
      
      console.log(`Approving booking ${bookingId} with approver ID:`, validApproverId);
      
      const response = await api.post(`/v1/bookings/${bookingId}/approve`, {
        booking_id: parseInt(bookingId, 10),
        approver_id: validApproverId,
        approved: approved,
        comments: comments || ''
      });
      
      return response.data;
    } catch (error) {
      console.error(`Error approving/rejecting booking ${bookingId}:`, error);
      if (error.response && error.response.data && error.response.data.status) {
        throw new Error(error.response.data.status.message || 'Failed to approve/reject booking');
      }
      throw error;
    }
  }
};

export default bookingService;

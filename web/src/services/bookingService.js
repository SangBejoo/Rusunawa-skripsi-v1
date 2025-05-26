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
      
      return formatBookingResponse(response.data);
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
      
      if (response.data && Array.isArray(response.data.bookings)) {
        response.data.bookings.forEach((booking, index) => {
          if (booking.bookingId !== undefined) {
            console.log(`Admin bookingService.getBookings: Booking item [${index}] has bookingId: ${booking.bookingId}`);
          } else if (booking.id !== undefined) {
            console.log(`Admin bookingService.getBookings: Booking item [${index}] has id: ${booking.id} (should ideally be bookingId)`);
          } else if (booking.booking_id !== undefined) {
            console.warn(`Admin bookingService.getBookings: Booking item [${index}] has booking_id: ${booking.booking_id}. This should have been converted to bookingId by the gRPC gateway.`);
          } else {
            console.error(`Admin bookingService.getBookings: Booking item [${index}] is MISSING bookingId, id, and booking_id. Full object:`, JSON.stringify(booking, null, 2));
          }
        });
      } else {
        console.error("Admin bookingService.getBookings: Invalid response structure from API. Expected { bookings: [], total_count: X }, Got:", response.data);
        throw new Error('Invalid response format for bookings list');
      }
      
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
      
      const response = await api.get(`/v1/tenants/${tenantId}/bookings`, { params });
      
      if (!response.data || !Array.isArray(response.data.bookings)) {
        throw new Error('Invalid response format for tenant bookings list');
      }
      
      return response.data;
    } catch (error) {
      console.error(`Error fetching tenant bookings for tenant ${tenantId}:`, error);
      if (error.response && error.response.data && error.response.data.status) {
        throw new Error(error.response.data.status.message || 'Failed to get tenant bookings');
      }
      throw error;
    }
  },

  // Cancel a booking
  async cancelBooking(bookingId) {
    try {
      const response = await api.put(`/v1/bookings/${bookingId}/status`, {
        status: 'cancelled'
      });
      
      return formatBookingResponse(response.data);
    } catch (error) {
      console.error(`Error cancelling booking ${bookingId}:`, error);
      if (error.response && error.response.data && error.response.data.status) {
        throw new Error(error.response.data.status.message || `Failed to cancel booking ${bookingId}`);
      }
      throw error;
    }
  },

  // Approve or reject a booking
  async approveBooking(bookingId, approverId, approved, comments) {
    try {
      const response = await api.post(`/v1/bookings/${bookingId}/approve`, {
        approver_id: approverId,
        approved,
        comments
      });
      
      return formatBookingResponse(response.data);
    } catch (error) {
      console.error(`Error processing booking approval for ${bookingId}:`, error);
      if (error.response && error.response.data && error.response.data.status) {
        throw new Error(error.response.data.status.message || 'Failed to process booking approval');
      }
      throw error;
    }
  }
};

export default bookingService;

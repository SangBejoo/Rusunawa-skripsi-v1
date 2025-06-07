import api from '../../utils/api';

const bookingService = {
  // Create a new booking
  async createBooking(bookingData) {
    try {
      // Format data according to proto/schema expectations
      const formattedData = {
        tenant_id: typeof bookingData.tenant_id === 'string' ? 
          parseInt(bookingData.tenant_id) : bookingData.tenant_id,
        room_id: typeof bookingData.room_id === 'string' ? 
          parseInt(bookingData.room_id) : bookingData.room_id,
        // Use field names consistent with proto: check_in_date and check_out_date
        check_in_date: bookingData.start_date || bookingData.check_in_date,
        check_out_date: bookingData.end_date || bookingData.check_out_date
      };
      
      console.log('Creating booking request:', formattedData);
      const response = await api.post('/v1/bookings', formattedData);
      
      // Log and validate response
      console.log('Booking API response:', response.data);
      
      // If response has no booking data but status is success, create a placeholder
      if (response.data && 
          response.data.status && 
          response.data.status.status === 'success' && 
          !response.data.booking) {
        
        console.warn('API returned success but no booking data, creating placeholder');
        response.data.booking = {
          booking_id: 'pending',  // Use placeholder ID 
          tenant_id: formattedData.tenant_id,
          room_id: formattedData.room_id,
          check_in_date: formattedData.check_in_date,
          check_out_date: formattedData.check_out_date,
          status: 'pending',
          created_at: new Date().toISOString()
        };
      }
      
      return response.data;
    } catch (error) {
      console.error('Error creating booking:', error);
      
      // Add additional error handling
      if (error.response && error.response.data) {
        console.error('Error response data:', error.response.data);
      }
      
      throw error;
    }
  },

  // Get tenant's bookings
  async getTenantBookings(tenantId, status = null, page = 1, limit = 10) {
    try {
      // Convert ID to number to match proto expectations
      const numericTenantId = typeof tenantId === 'string' ? parseInt(tenantId) : tenantId;
      
      const params = { page, limit };
      if (status) {
        params.status = status;
      }
      
      const response = await api.get(`/v1/tenants/${numericTenantId}/bookings`, { params });
      return response.data;
    } catch (error) {
      console.error(`Error fetching bookings for tenant ${tenantId}:`, error);
      throw error;
    }
  },

  // Get booking details
  async getBooking(bookingId) {
    try {
      // Convert ID to number to match proto expectations
      const numericBookingId = typeof bookingId === 'string' ? parseInt(bookingId) : bookingId;
      
      const response = await api.get(`/v1/bookings/${numericBookingId}`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching booking ${bookingId}:`, error);
      throw error;
    }
  },

  // Cancel booking
  async cancelBooking(bookingId) {
    try {
      // Convert ID to number to match proto expectations
      const numericBookingId = typeof bookingId === 'string' ? parseInt(bookingId) : bookingId;
      
      const response = await api.put(`/v1/bookings/${numericBookingId}/status`, {
        status: 'cancelled'
      });
      return response.data;
    } catch (error) {
      console.error(`Error cancelling booking ${bookingId}:`, error);
      throw error;
    }
  },

  // Get all bookings (admin function)
  async getBookings(page = 1, limit = 10, status = null, startDate = null, endDate = null) {
    try {
      const params = { page, limit };
      
      if (status) params.status = status;
      if (startDate) params.start_date = startDate.toISOString();
      if (endDate) params.end_date = endDate.toISOString();
      
      const response = await api.get('/v1/bookings', { params });
      return response.data;
    } catch (error) {
      console.error('Error fetching bookings:', error);
      throw error;
    }
  },

  // Approve or reject booking (admin function)
  async approveBooking(bookingId, approverId, approved, comments) {
    try {
      // Convert IDs to numbers to match proto expectations
      const numericBookingId = typeof bookingId === 'string' ? parseInt(bookingId) : bookingId;
      const numericApproverId = typeof approverId === 'string' ? parseInt(approverId) : approverId;
      
      const response = await api.post(`/v1/bookings/${numericBookingId}/approve`, {
        approver_id: numericApproverId,
        approved: approved,
        comments: comments
      });
      return response.data;
    } catch (error) {
      console.error(`Error approving/rejecting booking ${bookingId}:`, error);
      throw error;
    }
  },
  
  // Update booking status
  async updateBookingStatus(bookingId, status) {
    try {
      // Convert ID to number to match proto expectations
      const numericBookingId = typeof bookingId === 'string' ? parseInt(bookingId) : bookingId;
      
      const response = await api.put(`/v1/bookings/${numericBookingId}/status`, { status });
      return response.data;
    } catch (error) {
      console.error(`Error updating booking ${bookingId} status:`, error);
      throw error;
    }
  },
  
  // Calculate booking price (client-side helper)
  calculateBookingPrice(room, startDate, endDate) {
    if (!room || !startDate || !endDate) {
      return 0;
    }

    // Convert string dates to Date objects if needed
    const start = typeof startDate === 'string' ? new Date(startDate) : startDate;
    const end = typeof endDate === 'string' ? new Date(endDate) : endDate;
    
    // Calculate the number of days
    const diffTime = Math.abs(end - start);
    const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
    
    // Get the rate as a number
    const rate = typeof room.rate === 'string' ? parseFloat(room.rate) : room.rate;
    
    // Return the total price
    return diffDays * rate;
  }
};

export default bookingService;

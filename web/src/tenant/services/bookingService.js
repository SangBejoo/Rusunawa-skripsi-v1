import api from '../../utils/api';

const bookingService = {
  // Create a new booking
  async createBooking(bookingData) {
    try {
      console.log('Creating booking request:', bookingData);
      const response = await api.post('/v1/bookings', bookingData);
      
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
          tenant_id: bookingData.tenant_id,
          room_id: bookingData.room_id,
          start_date: bookingData.start_date,
          end_date: bookingData.end_date,
          status: 'pending',
          created_at: new Date().toISOString(),
          // Add other fields with default values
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
      const params = { page, limit };
      if (status) {
        params.status = status;
      }
      
      const response = await api.get(`/v1/tenants/${tenantId}/bookings`, { params });
      return response.data;
    } catch (error) {
      console.error(`Error fetching bookings for tenant ${tenantId}:`, error);
      throw error;
    }
  },

  // Get booking details
  async getBooking(bookingId) {
    try {
      const response = await api.get(`/v1/bookings/${bookingId}`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching booking ${bookingId}:`, error);
      throw error;
    }
  },

  // Cancel booking
  async cancelBooking(bookingId) {
    try {
      const response = await api.put(`/v1/bookings/${bookingId}/status`, {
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
      const response = await api.post(`/v1/bookings/${bookingId}/approve`, {
        approver_id: approverId,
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
      const response = await api.put(`/v1/bookings/${bookingId}/status`, { status });
      return response.data;
    } catch (error) {
      console.error(`Error updating booking ${bookingId} status:`, error);
      throw error;
    }
  },
  
  // Calculate booking price (client-side helper)
  calculateBookingPrice(room, startDate, endDate) {
    if (!room || !startDate || !endDate) return 0;
    
    const start = new Date(startDate);
    const end = new Date(endDate);
    const days = Math.ceil((end - start) / (1000 * 60 * 60 * 24));
    
    if (room.rental_type === 'harian') {
      return room.rate * days;
    } else if (room.rental_type === 'bulanan') {
      const months = Math.ceil(days / 30);
      return room.rate * months;
    }
    
    return room.rate;
  },
  
  // Check room availability for a specific date range
  async checkRoomAvailability(roomId, startDate, endDate) {
    try {
      const params = {
        start_date: startDate.toISOString(),
        end_date: endDate.toISOString()
      };
      
      const response = await api.get(`/v1/rooms/${roomId}/availability`, { params });
      return response.data;
    } catch (error) {
      console.error(`Error checking room ${roomId} availability:`, error);
      throw error;
    }
  }
};

export default bookingService;

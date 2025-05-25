import api from '../utils/api';

const bookingService = {
  // Get all bookings (paginated)
  async getBookings(page = 1, limit = 10, status = '', startDate = null, endDate = null) {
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

  // Get tenant's bookings
  async getTenantBookings(tenantId, page = 1, limit = 10, status = '') {
    try {
      const params = { page, limit };
      if (status) params.status = status;
      
      const response = await api.get(`/v1/tenants/${tenantId}/bookings`, { params });
      return response.data;
    } catch (error) {
      console.error(`Error fetching bookings for tenant ${tenantId}:`, error);
      throw error;
    }
  },

  // Get recent bookings for dashboard
  async getRecentBookings(limit = 5) {
    try {
      const response = await api.get('/v1/bookings', { 
        params: { 
          page: 1, 
          limit, 
          sort_by: 'created_at',
          sort_order: 'desc'
        }
      });
      return response.data;
    } catch (error) {
      console.error('Error fetching recent bookings:', error);
      throw error;
    }
  },

  // Get a specific booking
  async getBooking(bookingId) {
    try {
      const response = await api.get(`/v1/bookings/${bookingId}`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching booking ${bookingId}:`, error);
      throw error;
    }
  },

  // Create a booking
  async createBooking(bookingData) {
    try {
      const response = await api.post('/v1/bookings', bookingData);
      return response.data;
    } catch (error) {
      console.error('Error creating booking:', error);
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

  // Approve or reject a booking
  async approveBooking(bookingId, approverId, approved, comments) {
    try {
      const response = await api.post(`/v1/bookings/${bookingId}/approve`, {
        approver_id: approverId,
        approved,
        comments
      });
      return response.data;
    } catch (error) {
      console.error(`Error approving/rejecting booking ${bookingId}:`, error);
      throw error;
    }
  }
};

export default bookingService;

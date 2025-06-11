import api from '../utils/apiClient';

const bookingService = {
  /**
   * Get all bookings with pagination and filters
   */
  getBookings: async (params = {}) => {
    try {
      const response = await api.get('/bookings', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch bookings');
    }
  },

  /**
   * Get booking by ID
   */
  getBookingById: async (bookingId) => {
    try {
      const response = await api.get(`/bookings/${bookingId}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch booking details');
    }
  },

  /**
   * Create new booking
   */
  createBooking: async (bookingData) => {
    try {
      const response = await api.post('/bookings', bookingData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to create booking');
    }
  },

  /**
   * Update booking
   */
  updateBooking: async (bookingId, bookingData) => {
    try {
      const response = await api.put(`/bookings/${bookingId}`, bookingData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update booking');
    }
  },

  /**
   * Update booking status
   */
  updateBookingStatus: async (bookingId, statusData) => {
    try {
      const response = await api.put(`/bookings/${bookingId}/status`, statusData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update booking status');
    }
  },

  /**
   * Approve booking
   */
  approveBooking: async (bookingId, approvalData) => {
    try {
      const response = await api.post(`/bookings/${bookingId}/approve`, approvalData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to approve booking');
    }
  },

  /**
   * Reject booking
   */
  rejectBooking: async (bookingId, rejectionData) => {
    try {
      const response = await api.post(`/bookings/${bookingId}/reject`, rejectionData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to reject booking');
    }
  },

  /**
   * Cancel booking
   */
  cancelBooking: async (bookingId, cancellationData) => {
    try {
      const response = await api.post(`/bookings/${bookingId}/cancel`, cancellationData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to cancel booking');
    }
  },

  /**
   * Get booking payment status
   */
  getBookingPaymentStatus: async (bookingId) => {
    try {
      const response = await api.get(`/bookings/${bookingId}/payment-status`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch booking payment status');
    }
  },

  /**
   * Generate booking invoice
   */
  generateBookingInvoice: async (bookingId) => {
    try {
      const response = await api.post(`/bookings/${bookingId}/invoice`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to generate booking invoice');
    }
  },

  /**
   * Get booking calendar data
   */
  getBookingCalendar: async (params = {}) => {
    try {
      const response = await api.get('/bookings/calendar', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch booking calendar');
    }
  },

  /**
   * Get pending bookings
   */
  getPendingBookings: async (params = {}) => {
    try {
      const response = await api.get('/bookings/pending', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch pending bookings');
    }
  },

  /**
   * Get booking statistics
   */
  getBookingStatistics: async (period = '30d') => {
    try {
      const response = await api.get(`/bookings/statistics?period=${period}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch booking statistics');
    }
  },

  /**
   * Export bookings
   */
  exportBookings: async (params = {}) => {
    try {
      const response = await api.get('/bookings/export', { 
        params,
        responseType: 'blob'
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to export bookings');
    }
  }
};

export default bookingService;

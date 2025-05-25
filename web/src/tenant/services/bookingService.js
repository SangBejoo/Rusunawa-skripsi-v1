import api from '../../utils/api';

const bookingService = {
  // Create a new booking
  async createBooking(bookingData) {
    try {
      const response = await api.post('/v1/bookings', bookingData);
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Get tenant's bookings
  async getTenantBookings(tenantId, status = null, page = 1, limit = 10) {
    try {
      const params = { page, limit };
      if (status) params.status = status;
      
      const response = await api.get(`/v1/tenants/${tenantId}/bookings`, { params });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Get booking details
  async getBooking(bookingId) {
    try {
      const response = await api.get(`/v1/bookings/${bookingId}`);
      return response.data;
    } catch (error) {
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
      throw error;
    }
  },

  // Upload payment receipt
  async uploadPaymentReceipt(invoiceId, receiptImage, fileType) {
    try {
      const formData = new FormData();
      formData.append('receipt_image', receiptImage);
      formData.append('file_type', fileType);
      
      const response = await api.post(`/v1/invoices/${invoiceId}/receipt`, formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      });
      return response.data;
    } catch (error) {
      throw error;
    }
  },
};

export default bookingService;

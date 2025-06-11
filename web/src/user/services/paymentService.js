import api from '../utils/apiClient';

const paymentService = {
  /**
   * Get all payments with pagination and filters
   */
  getPayments: async (params = {}) => {
    try {
      const response = await api.get('/payments', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch payments');
    }
  },

  /**
   * Get payment by ID
   */
  getPaymentById: async (paymentId) => {
    try {
      const response = await api.get(`/payments/${paymentId}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch payment details');
    }
  },

  /**
   * Create manual payment
   */
  createManualPayment: async (paymentData) => {
    try {
      const response = await api.post('/payments/manual', paymentData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to create manual payment');
    }
  },

  /**
   * Verify payment
   */
  verifyPayment: async (paymentId, verificationData) => {
    try {
      const response = await api.post(`/payments/${paymentId}/verify`, verificationData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to verify payment');
    }
  },

  /**
   * Get pending payments
   */
  getPendingPayments: async (params = {}) => {
    try {
      const response = await api.get('/payments/pending', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch pending payments');
    }
  },

  /**
   * Process Midtrans callback
   */
  processMidtransCallback: async (callbackData) => {
    try {
      const response = await api.post('/payments/midtrans-callback', callbackData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to process Midtrans callback');
    }
  },

  /**
   * Get payment statistics
   */
  getPaymentStatistics: async (period = '30d') => {
    try {
      const response = await api.get(`/payments/statistics?period=${period}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch payment statistics');
    }
  },

  /**
   * Get payment reports
   */
  getPaymentReports: async (params = {}) => {
    try {
      const response = await api.get('/payments/reports', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch payment reports');
    }
  },

  /**
   * Export payments
   */
  exportPayments: async (params = {}) => {
    try {
      const response = await api.get('/payments/export', { 
        params,
        responseType: 'blob'
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to export payments');
    }
  },

  /**
   * Get all invoices
   */
  getInvoices: async (params = {}) => {
    try {
      const response = await api.get('/invoices', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch invoices');
    }
  },

  /**
   * Get invoice by ID
   */
  getInvoiceById: async (invoiceId) => {
    try {
      const response = await api.get(`/invoices/${invoiceId}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch invoice details');
    }
  },

  /**
   * Generate invoice
   */
  generateInvoice: async (invoiceData) => {
    try {
      const response = await api.post('/invoices/generate', invoiceData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to generate invoice');
    }
  },

  /**
   * Update invoice
   */
  updateInvoice: async (invoiceId, invoiceData) => {
    try {
      const response = await api.put(`/invoices/${invoiceId}`, invoiceData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update invoice');
    }
  },

  /**
   * Delete invoice
   */
  deleteInvoice: async (invoiceId) => {
    try {
      const response = await api.delete(`/invoices/${invoiceId}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to delete invoice');
    }
  },

  /**
   * Send invoice reminder
   */
  sendInvoiceReminder: async (invoiceId) => {
    try {
      const response = await api.post(`/invoices/${invoiceId}/reminder`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to send invoice reminder');
    }
  }
};

export default paymentService;

import api from '../../utils/api';

const paymentService = {
  // Create a new payment
  async createPayment(invoiceId, paymentMethod) {
    try {
      const response = await api.post('/v1/payments', { 
        invoice_id: invoiceId, 
        payment_method: paymentMethod 
      });
      return response.data;
    } catch (error) {
      console.error('Error creating payment:', error);
      throw error;
    }
  },

  // Get payment by ID
  async getPayment(paymentId) {
    try {
      const response = await api.get(`/v1/payments/${paymentId}`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching payment ${paymentId}:`, error);
      throw error;
    }
  },

  // Get payment by invoice ID
  async getPaymentByInvoice(invoiceId) {
    try {
      const response = await api.get(`/v1/invoices/${invoiceId}/payment`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching payment for invoice ${invoiceId}:`, error);
      throw error;
    }
  },

  // Update payment status
  async updatePaymentStatus(paymentId, status) {
    try {
      const response = await api.put(`/v1/payments/${paymentId}/status`, { status });
      return response.data;
    } catch (error) {
      console.error(`Error updating payment ${paymentId} status:`, error);
      throw error;
    }
  },

  // Upload receipt for manual payment
  async uploadReceipt(paymentId, receiptFile) {
    try {
      const formData = new FormData();
      formData.append('receipt_image', receiptFile);
      formData.append('file_type', receiptFile.type);
      
      const response = await api.post(
        `/v1/payments/${paymentId}/upload-receipt`,
        formData,
        {
          headers: {
            'Content-Type': 'multipart/form-data'
          }
        }
      );
      return response.data;
    } catch (error) {
      console.error(`Error uploading receipt for payment ${paymentId}:`, error);
      throw error;
    }
  },

  // Get tenant payments
  async getTenantPayments(tenantId, status = '', page = 1, limit = 10) {
    try {
      const params = { page, limit };
      if (status) {
        params.status = status;
      }
      
      const response = await api.get(`/v1/tenants/${tenantId}/payments`, { params });
      return response.data;
    } catch (error) {
      console.error(`Error fetching payments for tenant ${tenantId}:`, error);
      throw error;
    }
  },
  
  // Check Midtrans payment status
  async checkMidtransPaymentStatus(paymentId) {
    try {
      const response = await api.get(`/v1/payments/${paymentId}/midtrans-status`);
      return response.data;
    } catch (error) {
      console.error(`Error checking Midtrans status for payment ${paymentId}:`, error);
      throw error;
    }
  },
  
  // Get available payment methods
  async getPaymentMethods() {
    try {
      // This could be a real API call in production
      // Return mock data for now
      return {
        methods: [
          { id: 'bank_transfer', name: 'Bank Transfer', type: 'manual' },
          { id: 'midtrans_bca', name: 'BCA Virtual Account', type: 'online' },
          { id: 'midtrans_bni', name: 'BNI Virtual Account', type: 'online' },
          { id: 'midtrans_gopay', name: 'GoPay', type: 'online' },
          { id: 'midtrans_qris', name: 'QRIS', type: 'online' },
        ]
      };
    } catch (error) {
      console.error('Error fetching payment methods:', error);
      throw error;
    }
  }
};

export default paymentService;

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
  },

  // Get invoice by ID
  async getInvoice(invoiceId) {
    try {
      // Convert ID to number to match proto expectations
      const numericInvoiceId = typeof invoiceId === 'string' ? parseInt(invoiceId) : invoiceId;
      
      const response = await api.get(`/v1/invoices/${numericInvoiceId}`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching invoice ${invoiceId}:`, error);
      throw error;
    }
  },

  // Get tenant's invoices
  async getTenantInvoices(tenantId, status = null, page = 1, limit = 10) {
    try {
      // Convert ID to number to match proto expectations
      const numericTenantId = typeof tenantId === 'string' ? parseInt(tenantId) : tenantId;
      
      const params = { page, limit };
      if (status) {
        params.status = status;
      }
      
      const response = await api.get(`/v1/tenants/${numericTenantId}/invoices`, { params });
      return response.data;
    } catch (error) {
      console.error(`Error fetching invoices for tenant ${tenantId}:`, error);
      throw error;
    }
  },

  // Generate invoice with payment link for a booking
  async generateInvoiceWithPaymentLink(bookingId, methodId = 1) {
    try {
      // Convert IDs to numbers to match proto expectations
      const numericBookingId = typeof bookingId === 'string' ? parseInt(bookingId) : bookingId;
      const numericMethodId = typeof methodId === 'string' ? parseInt(methodId) : methodId;
      
      const response = await api.post(`/v1/bookings/${numericBookingId}/generate-invoice`, {
        method_id: numericMethodId
      });
      return response.data;
    } catch (error) {
      console.error(`Error generating invoice for booking ${bookingId}:`, error);
      throw error;
    }
  },

  // Upload manual payment receipt
  async uploadPaymentReceipt(invoiceId, file, notes = '') {
    try {
      // Convert ID to number to match proto expectations
      const numericInvoiceId = typeof invoiceId === 'string' ? parseInt(invoiceId) : invoiceId;
      
      // Create form data for file upload
      const formData = new FormData();
      formData.append('invoice_id', numericInvoiceId);
      formData.append('content', file);
      formData.append('file_name', file.name);
      formData.append('file_type', file.type);
      formData.append('notes', notes);
      
      const response = await api.post(`/v1/invoices/${numericInvoiceId}/receipt`, formData, {
        headers: {
          'Content-Type': 'multipart/form-data'
        }
      });
      return response.data;
    } catch (error) {
      console.error(`Error uploading payment receipt for invoice ${invoiceId}:`, error);
      throw error;
    }
  },

  // Get payment receipt image
  async getPaymentReceiptImage(paymentId) {
    try {
      // Convert ID to number to match proto expectations
      const numericPaymentId = typeof paymentId === 'string' ? parseInt(paymentId) : paymentId;
      
      const response = await api.get(`/v1/payments/${numericPaymentId}/receipt-image`, {
        responseType: 'blob'
      });
      return response.data;
    } catch (error) {
      console.error(`Error fetching receipt image for payment ${paymentId}:`, error);
      throw error;
    }
  },

  // Update invoice status
  async updateInvoiceStatus(invoiceId, status, midtransPaymentId = null) {
    try {
      // Convert ID to number to match proto expectations
      const numericInvoiceId = typeof invoiceId === 'string' ? parseInt(invoiceId) : invoiceId;
      
      const data = { status };
      if (midtransPaymentId) {
        data.midtrans_payment_id = midtransPaymentId;
      }
      
      const response = await api.put(`/v1/invoices/${numericInvoiceId}/status`, data);
      return response.data;
    } catch (error) {
      console.error(`Error updating invoice ${invoiceId} status:`, error);
      throw error;
    }
  },

  // Handle Midtrans payment callback (usually called by the server, not directly from client)
  async handlePaymentCallback(callbackData) {
    try {
      const response = await api.post('/v1/payments/callback', callbackData);
      return response.data;
    } catch (error) {
      console.error('Error handling payment callback:', error);
      throw error;
    }
  }
};

export default paymentService;

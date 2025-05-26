import api from '../utils/api';

const invoiceService = {
  // Create a new invoice
  async createInvoice(invoiceData) {
    try {
      // Format the due date to ISO format if it's a string date
      if (invoiceData.due_date && typeof invoiceData.due_date === 'string') {
        invoiceData.due_date = new Date(invoiceData.due_date).toISOString();
      }
      
      const response = await api.post('/v1/invoices', invoiceData);
      return response.data;
    } catch (error) {
      console.error('Error creating invoice:', error);
      throw error;
    }
  },

  // Get a specific invoice
  async getInvoice(invoiceId) {
    try {
      const response = await api.get(`/v1/invoices/${invoiceId}`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching invoice ${invoiceId}:`, error);
      throw error;
    }
  },

  // Get all invoices (admin function)
  async getInvoices(page = 1, limit = 10, status = null) {
    try {
      const params = { page, limit };
      if (status) {
        params.status = status;
      }
      
      const response = await api.get('/v1/invoices', { params });
      return response.data;
    } catch (error) {
      console.error('Error fetching invoices:', error);
      throw error;
    }
  },

  // Get tenant's invoices
  async getTenantInvoices(tenantId, page = 1, limit = 10, status = null) {
    try {
      const params = { page, limit };
      if (status) {
        params.status = status;
      }
      
      const response = await api.get(`/v1/tenants/${tenantId}/invoices`, { params });
      return response.data;
    } catch (error) {
      console.error(`Error fetching invoices for tenant ${tenantId}:`, error);
      throw error;
    }
  },

  // Update invoice status
  async updateInvoiceStatus(invoiceId, status, paymentId = null) {
    try {
      const payload = { status };
      if (paymentId) {
        payload.midtrans_payment_id = paymentId;
      }
      
      const response = await api.put(`/v1/invoices/${invoiceId}/status`, payload);
      return response.data;
    } catch (error) {
      console.error(`Error updating invoice ${invoiceId} status:`, error);
      throw error;
    }
  },

  // Upload payment receipt
  async uploadPaymentReceipt(invoiceId, file, fileType) {
    try {
      // Create FormData for file upload
      const formData = new FormData();
      formData.append('receipt_image', file);
      formData.append('file_type', fileType);
      
      const response = await api.post(`/v1/invoices/${invoiceId}/receipt`, formData, {
        headers: {
          'Content-Type': 'multipart/form-data'
        }
      });
      return response.data;
    } catch (error) {
      console.error(`Error uploading receipt for invoice ${invoiceId}:`, error);
      throw error;
    }
  }
};

export default invoiceService;

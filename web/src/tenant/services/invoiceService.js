import api from '../../utils/api';
import { toInteger } from '../components/helpers/typeConverters';

const invoiceService = {
  // Get invoice details
  async getInvoice(invoiceId) {
    try {
      // Convert ID to number to match proto expectations
      const numericInvoiceId = toInteger(invoiceId);
      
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
      const numericTenantId = toInteger(tenantId);
      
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

  // Upload payment receipt for an invoice
  async uploadPaymentReceipt(invoiceId, file, notes = '') {
    try {
      // Convert ID to number to match proto expectations
      const numericInvoiceId = toInteger(invoiceId);
      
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

  // Generate an invoice for a booking
  async generateInvoiceWithPaymentLink(bookingId, methodId = 1) {
    try {
      // Convert IDs to numbers to match proto expectations
      const numericBookingId = toInteger(bookingId);
      const numericMethodId = toInteger(methodId);
      
      const response = await api.post(`/v1/bookings/${numericBookingId}/generate-invoice`, {
        method_id: numericMethodId
      });
      return response.data;
    } catch (error) {
      console.error(`Error generating invoice for booking ${bookingId}:`, error);
      throw error;
    }
  },

  // Get payment methods
  async getPaymentMethods() {
    try {
      const response = await api.get('/v1/payment-methods');
      return response.data;
    } catch (error) {
      console.error('Error fetching payment methods:', error);
      throw error;
    }
  }
};

export default invoiceService;

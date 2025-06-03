import api from '../utils/api';

const invoiceService = {
  /**
   * Get all invoices with pagination and filtering
   */
  getInvoices: async (page = 1, limit = 10, status = '', paymentMethod = '', search = '') => {
    try {
      const params = {
        page,
        limit,
        ...(status && { status }),
        ...(paymentMethod && { payment_method: paymentMethod }),
        ...(search && { search })
      };
      
      return await api.invoices.getAll(params);
    } catch (error) {
      console.error('Error in getInvoices:', error);
      throw error;
    }
  },
  
  /**
   * Get a single invoice by ID
   */
  getInvoice: async (invoiceId) => {
    try {
      return await api.invoices.getById(invoiceId);
    } catch (error) {
      console.error(`Error in getInvoice(${invoiceId}):`, error);
      throw error;
    }
  },
  
  /**
   * Update invoice status
   */
  updateInvoiceStatus: async (invoiceId, status, midtransPaymentId = null, paidAt = null) => {
    try {
      return await api.invoices.updateStatus(invoiceId, status, midtransPaymentId, paidAt);
    } catch (error) {
      console.error(`Error in updateInvoiceStatus(${invoiceId}, ${status}):`, error);
      throw error;
    }
  },
  
  /**
   * Upload payment receipt for manual payments
   */
  uploadReceipt: async (invoiceId, receiptFile) => {
    try {
      return await api.invoices.uploadReceipt(invoiceId, receiptFile);
    } catch (error) {
      console.error(`Error in uploadReceipt(${invoiceId}):`, error);
      throw error;
    }
  },
  
  /**
   * Process payment with Midtrans
   */
  processPayment: async (invoiceId) => {
    try {
      return await api.invoices.processPayment(invoiceId);
    } catch (error) {
      console.error(`Error in processPayment(${invoiceId}):`, error);
      throw error;
    }
  },
  
  /**
   * Download invoice receipt or generate invoice PDF
   */
  downloadInvoice: async (invoice) => {
    try {
      // If invoice has a receipt URL, open it in a new tab
      if (invoice.receiptUrl) {
        window.open(invoice.receiptUrl, '_blank');
        return { success: true };
      }
      
      // Otherwise fall back to the alert for now
      console.log('Downloading invoice', invoice);
      alert('Invoice download functionality will be implemented in production');
      
      return { success: false, message: 'Download not available' };
    } catch (error) {
      console.error(`Error in downloadInvoice:`, error);
      throw error;
    }
  }
};

export default invoiceService;

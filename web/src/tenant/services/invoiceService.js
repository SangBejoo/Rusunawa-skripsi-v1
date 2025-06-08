import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import tenantAuthService from './tenantAuthService';

const API_URL = `${API_BASE_URL}/v1/invoices`;

/**
 * Service for handling invoice-related operations
 */
const invoiceService = {
  /**
   * Get an invoice by ID
   * @param {number} invoiceId - The invoice ID
   * @returns {Promise<Object>} The invoice data
   */
  getInvoice: async (invoiceId) => {
    try {
      // Add authorization header if logged in
      const token = tenantAuthService.getToken();
      const config = token ? { headers: { Authorization: `Bearer ${token}` } } : {};
      
      const response = await axios.get(`${API_URL}/${invoiceId}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching invoice ${invoiceId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch invoice details' };
    }
  },

  /**
   * Get invoices for the current tenant
   * @param {Object} params - Query parameters for filtering
   * @returns {Promise<Object>} The tenant's invoices
   */
  getTenantInvoices: async (params = {}) => {
    try {
      // Get current tenant ID
      const tenant = tenantAuthService.getCurrentTenant();
      if (!tenant) {
        throw new Error('No authenticated tenant found');
      }
      
      // Add authorization header
      const token = tenantAuthService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(
        `${API_BASE_URL}/v1/tenants/${tenant.tenantId}/invoices`, 
        { ...config, params }
      );
      
      return response.data;
    } catch (error) {
      console.error('Error fetching tenant invoices:', error);
      throw error.response?.data || { message: 'Failed to fetch tenant invoices' };
    }
  },

  /**
   * Update an invoice's status
   * @param {number} invoiceId - The invoice ID
   * @param {string} status - The new status
   * @param {string} midtransPaymentId - Optional Midtrans payment ID
   * @returns {Promise<Object>} The update response
   */
  updateInvoiceStatus: async (invoiceId, status, midtransPaymentId = null) => {
    try {
      // Add authorization header
      const token = tenantAuthService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const paidAt = status === 'paid' ? new Date().toISOString() : null;
      const payload = { status, midtransPaymentId, paidAt };
      
      const response = await axios.put(
        `${API_URL}/${invoiceId}/status`, 
        payload, 
        config
      );
      
      return response.data;
    } catch (error) {
      console.error(`Error updating status for invoice ${invoiceId}:`, error);
      throw error.response?.data || { message: 'Failed to update invoice status' };
    }
  },

  /**
   * Upload a payment receipt for an invoice
   * @param {number} invoiceId - The invoice ID
   * @param {Object} receiptData - The receipt data including file content
   * @returns {Promise<Object>} The upload response
   */
  uploadReceipt: async (invoiceId, receiptData) => {
    try {
      // Add authorization header
      const token = tenantAuthService.getToken();
      const config = { 
        headers: { 
          Authorization: `Bearer ${token}`,
          'Content-Type': 'application/json'
        } 
      };
      
      // For JSON-formatted request:
      const response = await axios.post(
        `${API_URL}/${invoiceId}/receipt`,
        receiptData,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error(`Error uploading receipt for invoice ${invoiceId}:`, error);
      throw error.response?.data || { message: 'Failed to upload receipt' };
    }
  }
};

export default invoiceService;

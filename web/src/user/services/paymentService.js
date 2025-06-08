import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import authService from './authService';

const API_URL = `${API_BASE_URL}/v1`;

/**
 * Service for handling payment-related operations for admin
 */
const paymentService = {
  /**
   * Get all invoices with optional filtering
   * @param {Object} params - Query parameters
   * @returns {Promise<Object>} Invoices data
   */
  getInvoices: async (params = {}) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` }, params };
      
      const response = await axios.get(`${API_URL}/invoices`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching invoices:', error);
      throw error.response?.data || { message: 'Failed to fetch invoices' };
    }
  },

  /**
   * Get a specific invoice
   * @param {number} invoiceId - The invoice ID
   * @returns {Promise<Object>} Invoice data
   */
  getInvoice: async (invoiceId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/invoices/${invoiceId}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching invoice ${invoiceId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch invoice' };
    }
  },

  /**
   * Update invoice status
   * @param {number} invoiceId - The invoice ID
   * @param {string} status - New status
   * @returns {Promise<Object>} Updated invoice
   */
  updateInvoiceStatus: async (invoiceId, status) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.put(
        `${API_URL}/invoices/${invoiceId}/status`,
        { status },
        config
      );
      
      return response.data;
    } catch (error) {
      console.error(`Error updating status for invoice ${invoiceId}:`, error);
      throw error.response?.data || { message: 'Failed to update invoice status' };
    }
  },

  /**
   * Approve a manual payment
   * @param {number} paymentId - The payment ID
   * @returns {Promise<Object>} Approval response
   */
  approveManualPayment: async (paymentId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(
        `${API_URL}/payments/${paymentId}/approve`,
        {},
        config
      );
      
      return response.data;
    } catch (error) {
      console.error(`Error approving payment ${paymentId}:`, error);
      throw error.response?.data || { message: 'Failed to approve payment' };
    }
  },

  /**
   * Reject a manual payment
   * @param {number} paymentId - The payment ID
   * @param {Object} rejectionData - Rejection reason
   * @returns {Promise<Object>} Rejection response
   */
  rejectManualPayment: async (paymentId, rejectionData) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(
        `${API_URL}/payments/${paymentId}/reject`,
        rejectionData,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error(`Error rejecting payment ${paymentId}:`, error);
      throw error.response?.data || { message: 'Failed to reject payment' };
    }
  },

  /**
   * Get payment receipt image
   * @param {number} paymentId - The payment ID
   * @returns {Promise<Object>} The receipt image data
   */
  getPaymentReceiptImage: async (paymentId) => {
    try {
      const token = authService.getToken();
      const config = { 
        headers: { Authorization: `Bearer ${token}` },
        responseType: 'arraybuffer'  // Important for image data
      };
      
      const response = await axios.get(
        `${API_URL}/payments/${paymentId}/receipt-image`,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error(`Error fetching receipt image for payment ${paymentId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch payment receipt image' };
    }
  },

  /**
   * Generate an invoice with payment link
   * @param {number} bookingId - The booking ID
   * @param {number} methodId - Payment method ID
   * @returns {Promise<Object>} Invoice and payment link data
   */
  generateInvoiceWithPaymentLink: async (bookingId, methodId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(
        `${API_URL}/bookings/${bookingId}/generate-invoice`,
        { method_id: methodId },
        config
      );
      
      return response.data;
    } catch (error) {
      console.error(`Error generating invoice for booking ${bookingId}:`, error);
      throw error.response?.data || { message: 'Failed to generate invoice' };
    }
  }
};

export default paymentService;

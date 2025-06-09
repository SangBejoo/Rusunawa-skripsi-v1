import axios from 'axios';
import { API_URL, getAuthHeader } from '../utils/apiConfig';
import authService from './authService';

// Create a function to get config with auth headers
const getConfig = () => ({
  headers: getAuthHeader()
});

/**
 * Service for handling payment-related operations
 */
const paymentService = {
  /**
   * Generate an invoice with payment link for a booking
   * @param {number} bookingId - The booking ID
   * @param {number} methodId - The payment method ID (1=Midtrans, 2=Manual)
   * @returns {Promise<Object>} The invoice and payment link data
   */
  generateInvoice: async (bookingId, methodId) => {
    try {
      // Add authorization header
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      // Log the request for debugging
      console.log(`Generating invoice for booking ${bookingId} with payment method ${methodId}`);
      
      const response = await axios.post(
        `${API_URL}/bookings/${bookingId}/invoice`,
        { method_id: methodId },
        config
      );
      
      // Log the response for debugging
      console.log("Generate invoice response:", response.data);
      
      // Format the response to standardize the fields
      return {
        invoice: response.data.invoice,
        paymentLink: response.data.paymentLink,
        payment_url: response.data.paymentUrl,
        invoice_id: response.data.invoice?.invoiceId,
        status: response.data.status
      };
    } catch (error) {
      console.error(`Error generating invoice for booking ${bookingId}:`, error);
      throw error.response?.data || { message: 'Failed to generate invoice' };
    }
  },

  /**
   * Get available payment methods
   * @returns {Promise<Object>} The payment methods
   */
  getPaymentMethods: async () => {
    try {
      const response = await axios.get(`${API_URL}/payment-methods`);
      return response.data;
    } catch (error) {
      console.error('Error fetching payment methods:', error);
      throw error.response?.data || { message: 'Failed to fetch payment methods' };
    }
  },

  /**
   * Upload a payment receipt for an invoice
   * @param {number} invoiceId - The invoice ID
   * @param {Object} receiptData - The receipt data
   * @returns {Promise<Object>} The upload response
   */
  uploadPaymentReceipt: async (invoiceId, receiptData) => {
    try {
      // Add authorization header
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(
        `${API_URL}/invoices/${invoiceId}/receipt`,
        receiptData,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error(`Error uploading receipt for invoice ${invoiceId}:`, error);
      throw error.response?.data || { message: 'Failed to upload payment receipt' };
    }
  },

  /**
   * Get payment receipt image
   * @param {number} paymentId - The payment ID
   * @returns {Promise<Object>} The receipt image data
   */
  getPaymentReceiptImage: async (paymentId) => {
    try {
      // Add authorization header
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
   * Get payment link by room
   * @param {number} roomId - The room ID
   * @returns {Promise<Object>} The payment link data
   */
  getPaymentLinkByRoom: async (roomId) => {
    try {
      const response = await axios.get(`${API_URL}/rooms/${roomId}/payment-link`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching payment link for room ${roomId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch payment link' };
    }
  },

  /**
   * Check Midtrans payment status
   * @param {string} transactionId - The Midtrans transaction ID
   * @returns {Promise<Object>} The payment status data
   */
  checkMidtransPaymentStatus: async (transactionId) => {
    try {
      // Add authorization header if authenticated
      const token = authService.getToken();
      const config = token ? { headers: { Authorization: `Bearer ${token}` } } : {};
      
      console.log(`Checking payment status for transaction ID: ${transactionId}`);
      
      const response = await axios.get(
        `${API_URL}/payments/midtrans/${transactionId}/status`,
        config
      );
      
      console.log("Payment status check response:", response.data);
      return response.data;
    } catch (error) {
      console.error(`Error checking Midtrans payment status for transaction ${transactionId}:`, error);
      throw error.response?.data || { message: 'Failed to check payment status' };
    }
  },

  /**
   * Handle Midtrans payment callback
   * @param {Object} callbackData - The callback data from Midtrans
   * @returns {Promise<Object>} The update response
   */
  handlePaymentCallback: async (callbackData) => {
    try {
      // Add authorization header if authenticated
      const token = authService.getToken();
      const config = token ? { headers: { Authorization: `Bearer ${token}` } } : {};
      
      const response = await axios.post(
        `${API_URL}/payments/midtrans/callback`,
        callbackData,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error('Error handling payment callback:', error);
      throw error.response?.data || { message: 'Failed to process payment callback' };
    }
  },

  /**
   * Get payment by ID
   * @param {number} paymentId - The payment ID
   * @returns {Promise<Object>} Payment data
   */
  getPayment: async (paymentId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/payments/${paymentId}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching payment ${paymentId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch payment details' };
    }
  },
  
  /**
   * Get booking payments
   * @param {number} bookingId - The booking ID
   * @returns {Promise<Object>} Payments data
   */
  getBookingPayments: async (bookingId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/bookings/${bookingId}/payments`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching payments for booking ${bookingId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch booking payments' };
    }
  },
  
  /**
   * Get Midtrans payment link
   * @param {Object} data - Object containing tenant_type and rental_type
   * @returns {Promise<Object>} Payment link data
   */
  getMidtransPaymentLink: async (data) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(`${API_URL}/payments/midtrans/link`, data, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching Midtrans payment link:', error);
      throw error.response?.data || { message: 'Failed to fetch payment link' };
    }
  },
  
  /**
   * Upload payment proof
   * @param {number} paymentId - The payment ID
   * @param {FormData} formData - Form data with the receipt file
   * @returns {Promise<Object>} Upload response
   */
  uploadPaymentProof: async (paymentId, formData) => {
    try {
      const token = authService.getToken();
      const config = { 
        headers: { 
          Authorization: `Bearer ${token}`,
          'Content-Type': 'multipart/form-data'
        } 
      };
      
      const response = await axios.post(
        `${API_URL}/payments/${paymentId}/proof`,
        formData,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error(`Error uploading payment proof for payment ${paymentId}:`, error);
      throw error.response?.data || { message: 'Failed to upload payment proof' };
    }
  },
  
  /**
   * Get tenant payment history
   * @param {number} tenantId - The tenant ID
   * @returns {Promise<Object>} The payment history
   */
  getPaymentHistory: async (tenantId) => {
    try {
      const response = await axios.get(`${API_URL}/tenants/${tenantId}/payment-history`, getConfig());
      return response.data;
    } catch (error) {
      console.error('Error fetching payment history:', error);
      throw error.response?.data || { message: 'Failed to fetch payment history' };
    }
  },

  /**
   * Get tenant invoice history
   * @param {number} tenantId - The tenant ID
   * @returns {Promise<Object>} The invoice history
   */
  getTenantInvoices: async (tenantId) => {
    try {
      const response = await axios.get(`${API_URL}/tenants/${tenantId}/invoices`, getConfig());
      return response.data;
    } catch (error) {
      console.error('Error fetching tenant invoices:', error);
      throw error.response?.data || { message: 'Failed to fetch tenant invoices' };
    }
  },
  
  /**
   * Get payment status for a booking
   * @param {number} bookingId - The booking ID
   * @returns {Promise<Object>} The payment status
   */
  getBookingPaymentStatus: async (bookingId) => {
    try {
      const response = await axios.get(`${API_URL}/bookings/${bookingId}/payment-status`, getConfig());
      return response.data;
    } catch (error) {
      console.error('Error fetching booking payment status:', error);
      throw error.response?.data || { message: 'Failed to fetch booking payment status' };
    }
  },
  
  /**
   * Get invoice details by ID
   * @param {number} invoiceId - The invoice ID
   * @returns {Promise<Object>} The invoice details
   */
  getInvoice: async (invoiceId) => {
    try {
      const response = await axios.get(`${API_URL}/invoices/${invoiceId}`, getConfig());
      return response.data;
    } catch (error) {
      console.error('Error fetching invoice:', error);
      throw error.response?.data || { message: 'Failed to fetch invoice details' };
    }
  },
};

export default paymentService;

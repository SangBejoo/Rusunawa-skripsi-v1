import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import tenantAuthService from './tenantAuthService';

const API_URL = `${API_BASE_URL}/v1`;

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
      const token = tenantAuthService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      // Log the request for debugging
      console.log(`Generating invoice for booking ${bookingId} with payment method ${methodId}`);
      
      const response = await axios.post(
        `${API_URL}/bookings/${bookingId}/generate-invoice`,
        { method_id: methodId },
        config
      );
      
      // Log the response for debugging
      console.log("Generate invoice response:", response.data);
      
      // Format the response to standardize the fields
      return {
        invoice: response.data.invoice,
        paymentLink: response.data.paymentLink,
        payment_url: response.data.paymentLink?.url,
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
      const token = tenantAuthService.getToken();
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
      const token = tenantAuthService.getToken();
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
   * @param {string} orderId - The Midtrans order ID
   * @returns {Promise<Object>} The payment status data
   */
  checkMidtransPaymentStatus: async (orderId) => {
    try {
      // Add authorization header if authenticated
      const token = tenantAuthService.getToken();
      const config = token ? { headers: { Authorization: `Bearer ${token}` } } : {};
      
      console.log(`Checking payment status for order ID: ${orderId}`);
      
      const response = await axios.get(
        `${API_URL}/payments/midtrans-status/${orderId}`,
        config
      );
      
      console.log("Payment status check response:", response.data);
      return response.data;
    } catch (error) {
      console.error(`Error checking Midtrans payment status for order ${orderId}:`, error);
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
      const token = tenantAuthService.getToken();
      const config = token ? { headers: { Authorization: `Bearer ${token}` } } : {};
      
      const response = await axios.post(
        `${API_URL}/payments/callback`,
        callbackData,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error('Error handling payment callback:', error);
      throw error.response?.data || { message: 'Failed to process payment callback' };
    }
  }
};

export default paymentService;

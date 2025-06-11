import axios from 'axios';
import { API_URL, getAuthHeader } from '../utils/apiConfig';
import authService from './authService';
import tenantAuthService from './tenantAuthService';

// Create a function to get config with auth headers
const getConfig = () => {
  try {
    // Try tenant auth first, fallback to regular auth
    const tenantToken = tenantAuthService.getToken();
    const regularToken = authService.getToken();
    const token = tenantToken || regularToken;
    
    return {
      headers: {
        'Authorization': token ? `Bearer ${token}` : '',
        'Content-Type': 'application/json'
      }
    };
  } catch (error) {
    return {
      headers: {
        'Content-Type': 'application/json'
      }
    };
  }
};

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
   * Generate invoice with Midtrans integration (NEW API)
   * @param {Object} invoiceData - Invoice generation data
   * @returns {Promise<Object>} The invoice and payment token
   */
  generateInvoiceWithMidtrans: async (invoiceData) => {
    try {
      const config = getConfig();
      console.log('Generating invoice with Midtrans:', invoiceData);
      
      const response = await axios.post(
        `${API_URL}/invoices/generate`,
        invoiceData,
        config
      );
      
      console.log('Generate invoice response:', response.data);
      return response.data;
    } catch (error) {
      console.error('Error generating invoice with Midtrans:', error);
      throw error.response?.data || { message: 'Failed to generate invoice with Midtrans' };
    }
  },
  /**
   * Get available payment methods
   * @returns {Promise<Object>} The payment methods
   */
  getPaymentMethods: async () => {
    try {
      // Use the correct endpoint for payment methods
      const config = getConfig();
      console.log('Fetching payment methods...');
      
      const response = await axios.get(`${API_URL}/payment-methods`, config);
      console.log('Payment methods response:', response.data);
      return response.data;
    } catch (error) {
      console.error('Error fetching payment methods:', error);
      
      // Return mock data as fallback if endpoint doesn't exist yet
      const mockPaymentMethods = {
        methods: [
          {
            methodId: 1,
            name: 'midtrans',
            description: 'Online Payment (Credit Card, Bank Transfer, E-Wallet)',
            enabled: true
          },
          {
            methodId: 2,
            name: 'manual',
            description: 'Manual Transfer with Receipt Upload',
            enabled: true
          }
        ]
      };
      
      console.warn('Using mock payment methods data');
      return mockPaymentMethods;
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
   * Create manual payment
   * @param {Object} paymentData - Manual payment data
   * @returns {Promise<Object>} The payment response
   */
  createManualPayment: async (paymentData) => {
    try {
      const config = getConfig();
      console.log('Creating manual payment:', paymentData);
      
      const response = await axios.post(
        `${API_URL}/payments/manual`,
        paymentData,
        config
      );
      
      console.log('Manual payment response:', response.data);
      return response.data;
    } catch (error) {
      console.error('Error creating manual payment:', error);
      throw error.response?.data || { message: 'Failed to create manual payment' };
    }
  },

  /**
   * Verify manual payment
   * @param {number} paymentId - The payment ID
   * @param {Object} verificationData - Verification data
   * @returns {Promise<Object>} The verification response
   */
  verifyPayment: async (paymentId, verificationData) => {
    try {
      const config = getConfig();
      console.log(`Verifying payment ${paymentId}:`, verificationData);
      
      const response = await axios.post(
        `${API_URL}/payments/${paymentId}/verify`,
        verificationData,
        config
      );
      
      console.log('Payment verification response:', response.data);
      return response.data;
    } catch (error) {
      console.error(`Error verifying payment ${paymentId}:`, error);
      throw error.response?.data || { message: 'Failed to verify payment' };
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
   * Get all payments
   * @returns {Promise<Object>} List of payments
   */
  getPayments: async () => {
    try {
      const config = getConfig();
      const response = await axios.get(`${API_URL}/payments`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching payments:', error);
      throw error.response?.data || { message: 'Failed to fetch payments' };
    }
  },

  /**
   * Get invoices
   * @returns {Promise<Object>} List of invoices
   */
  getInvoices: async () => {
    try {
      const config = getConfig();
      const response = await axios.get(`${API_URL}/invoices`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching invoices:', error);
      throw error.response?.data || { message: 'Failed to fetch invoices' };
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
   * Handle Midtrans callback (for frontend testing)
   * @param {Object} callbackData - The callback data from Midtrans
   * @returns {Promise<Object>} The update response
   */
  handleMidtransCallback: async (callbackData) => {
    try {
      const config = getConfig();
      
      const response = await axios.post(
        `${API_URL}/payments/midtrans-callback`,
        callbackData,
        config
      );
        return response.data;
    } catch (error) {
      console.error('Error handling Midtrans callback:', error);
      throw error.response?.data || { message: 'Failed to process Midtrans callback' };
    }
  },

  /**
   * Download payment receipt
   * @param {number} paymentId - The payment ID
   * @returns {Promise<Blob>} The receipt file
   */
  downloadReceipt: async (paymentId) => {
    try {
      const config = {
        ...getConfig(),
        responseType: 'blob'
      };
      
      const response = await axios.get(
        `${API_URL}/v1/payments/${paymentId}/receipt`,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error('Error downloading receipt:', error);
      throw error.response?.data || { message: 'Failed to download receipt' };
    }
  },

  /**
   * Download invoice as PDF
   * @param {number} invoiceId - The invoice ID
   * @returns {Promise<Blob>} The invoice PDF
   */
  downloadInvoicePDF: async (invoiceId) => {
    try {
      const config = {
        ...getConfig(),
        responseType: 'blob'
      };
      
      const response = await axios.get(
        `${API_URL}/v1/invoices/${invoiceId}/pdf`,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error('Error downloading invoice PDF:', error);
      throw error.response?.data || { message: 'Failed to download invoice PDF' };
    }
  },

  /**
   * Get payment statistics for tenant dashboard
   * @returns {Promise<Object>} Payment statistics
   */
  getPaymentStatistics: async () => {
    try {
      const config = getConfig();
      
      const response = await axios.get(
        `${API_URL}/v1/payments/statistics`,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error('Error fetching payment statistics:', error);
      throw error.response?.data || { message: 'Failed to fetch payment statistics' };
    }
  },

  /**
   * Get pending payments for the authenticated tenant
   * @returns {Promise<Object>} List of pending payments
   */
  getPendingPayments: async () => {
    try {
      const config = getConfig();
      
      const response = await axios.get(
        `${API_URL}/v1/payments/pending`,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error('Error fetching pending payments:', error);
      throw error.response?.data || { message: 'Failed to fetch pending payments' };
    }
  },

  /**
   * Get overdue invoices for the authenticated tenant
   * @returns {Promise<Object>} List of overdue invoices
   */
  getOverdueInvoices: async () => {
    try {
      const config = getConfig();
      
      const response = await axios.get(
        `${API_URL}/v1/invoices/overdue`,
        config
      );
        return response.data;
    } catch (error) {
      console.error('Error fetching overdue invoices:', error);
      throw error.response?.data || { message: 'Failed to fetch overdue invoices' };
    }
  },

  /**
   * Get invoices for a specific tenant
   * @param {number} tenantId - The tenant ID
   * @param {Object} params - Query parameters (status, page, limit)
   * @returns {Promise<Object>} The tenant invoices response
   */
  getTenantInvoices: async (tenantId, params = {}) => {
    try {
      const token = tenantAuthService.getToken();
      const config = { 
        headers: { Authorization: `Bearer ${token}` },
        params: params
      };
      
      console.log(`Fetching invoices for tenant ${tenantId}...`);
      
      const response = await axios.get(
        `${API_URL}/tenants/${tenantId}/invoices`,
        config
      );
      
      console.log('Tenant invoices response:', response.data);
      return response.data;
    } catch (error) {
      console.error(`Error fetching invoices for tenant ${tenantId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch tenant invoices' };
    }
  },

  /**
   * Get payments for a specific tenant
   * @param {number} tenantId - The tenant ID
   * @param {Object} params - Query parameters (status, page, limit)
   * @returns {Promise<Object>} The tenant payments response
   */
  getTenantPayments: async (tenantId, params = {}) => {
    try {
      const token = tenantAuthService.getToken();
      const config = { 
        headers: { Authorization: `Bearer ${token}` },
        params: params
      };
      
      console.log(`Fetching payments for tenant ${tenantId}...`);
      
      const response = await axios.get(
        `${API_URL}/tenants/${tenantId}/payments`,
        config
      );
      
      console.log('Tenant payments response:', response.data);
      return response.data;
    } catch (error) {
      console.error(`Error fetching payments for tenant ${tenantId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch tenant payments' };
    }
  }
};

export default paymentService;

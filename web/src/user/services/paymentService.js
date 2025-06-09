import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import { createApiClient, handleApiError } from '../utils/apiHelper';

// Create API client
const api = createApiClient();

/**
 * Get all payments with optional filtering
 * @param {Object} params - Query parameters for filtering
 * @returns {Promise} - List of payments
 */
const getPayments = async (params = {}) => {
  try {
    const response = await api.get('/payments', { params });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Get payment by ID
 * @param {number} id - Payment ID
 * @returns {Promise} - Payment details
 */
const getPaymentById = async (id) => {
  try {
    const response = await api.get(`/payments/${id}`);
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Approve a payment
 * @param {number} id - Payment ID
 * @param {string} comment - Approval comment (optional)
 * @returns {Promise} - Updated payment
 */
const approvePayment = async (id, comment = '') => {
  try {
    const response = await api.put(`/payments/${id}/approve`, { comment });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Reject a payment
 * @param {number} id - Payment ID
 * @param {string} reason - Rejection reason
 * @returns {Promise} - Updated payment
 */
const rejectPayment = async (id, reason) => {
  try {
    const response = await api.put(`/payments/${id}/reject`, { reason });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Download payment receipt
 * @param {number} id - Payment ID
 * @returns {Promise} - Binary file data
 */
const downloadReceipt = async (id) => {
  try {
    const response = await api.get(`/payments/${id}/receipt`, {
      responseType: 'blob'
    });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Get payment statistics
 * @param {Object} params - Query parameters
 * @returns {Promise} - Payment statistics
 */
const getPaymentStats = async (params = {}) => {
  try {
    const response = await api.get('/payments/stats', { params });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

const paymentService = {
  getPayments,
  getPaymentById,
  approvePayment,
  rejectPayment,
  downloadReceipt,
  getPaymentStats
};

export default paymentService;

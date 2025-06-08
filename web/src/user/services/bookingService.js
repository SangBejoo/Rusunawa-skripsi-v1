import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import authService from './authService';

const API_URL = `${API_BASE_URL}/v1/bookings`;

/**
 * Service for handling booking management operations for admin
 */
const bookingService = {
  /**
   * Get a list of bookings with optional filtering
   * @param {Object} params - Query parameters for filtering
   * @returns {Promise<Object>} The bookings response
   */
  getBookings: async (params = {}) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` }, params };
      
      const response = await axios.get(API_URL, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching bookings:', error);
      throw error.response?.data || { message: 'Failed to fetch bookings' };
    }
  },

  /**
   * Get booking details by ID
   * @param {number} bookingId - The booking ID
   * @returns {Promise<Object>} The booking details
   */
  getBooking: async (bookingId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/${bookingId}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching booking ${bookingId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch booking details' };
    }
  },

  /**
   * Create a new booking (admin can create on behalf of tenant)
   * @param {Object} bookingData - The booking data
   * @returns {Promise<Object>} The created booking
   */
  createBooking: async (bookingData) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(API_URL, bookingData, config);
      return response.data;
    } catch (error) {
      console.error('Error creating booking:', error);
      throw error.response?.data || { message: 'Failed to create booking' };
    }
  },

  /**
   * Update a booking's status
   * @param {number} bookingId - The booking ID
   * @param {string} status - The new status
   * @returns {Promise<Object>} The updated booking
   */
  updateBookingStatus: async (bookingId, status) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.put(`${API_URL}/${bookingId}/status`, { status }, config);
      return response.data;
    } catch (error) {
      console.error(`Error updating status for booking ${bookingId}:`, error);
      throw error.response?.data || { message: 'Failed to update booking status' };
    }
  },

  /**
   * Approve a booking
   * @param {number} bookingId - The booking ID
   * @param {Object} approvalData - The approval data
   * @returns {Promise<Object>} The approval response
   */
  approveBooking: async (bookingId, approvalData) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(`${API_URL}/${bookingId}/approve`, approvalData, config);
      return response.data;
    } catch (error) {
      console.error(`Error approving booking ${bookingId}:`, error);
      throw error.response?.data || { message: 'Failed to approve booking' };
    }
  }
};

export default bookingService;

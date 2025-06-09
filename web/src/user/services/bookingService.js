import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';

// Create axios instance for booking-related API calls
const api = axios.create({
  baseURL: `${API_BASE_URL}/v1/bookings`,
  headers: {
    'Content-Type': 'application/json'
  }
});

/**
 * Get all bookings with optional filtering
 * @param {Object} params - Query parameters for filtering
 * @returns {Promise} - List of bookings
 */
const getBookings = async (params = {}) => {
  try {
    const response = await api.get('/', { params });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get booking by ID
 * @param {number} id - Booking ID
 * @returns {Promise} - Booking details
 */
const getBookingById = async (id) => {
  try {
    const response = await api.get(`/${id}`);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Create new booking
 * @param {Object} bookingData - Booking data
 * @returns {Promise} - Created booking data
 */
const createBooking = async (bookingData) => {
  try {
    const response = await api.post('/', bookingData);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Update booking status
 * @param {number} id - Booking ID
 * @param {string} status - New booking status
 * @param {string} comment - Optional comment for status change
 * @returns {Promise} - Updated booking data
 */
const updateBookingStatus = async (id, status, comment = '') => {
  try {
    const response = await api.put(`/${id}/status`, { status, comment });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Cancel booking
 * @param {number} id - Booking ID
 * @param {string} reason - Cancellation reason
 * @returns {Promise} - Cancellation response
 */
const cancelBooking = async (id, reason = '') => {
  try {
    const response = await api.post(`/${id}/cancel`, { reason });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get tenant bookings
 * @param {number} tenantId - Tenant ID
 * @returns {Promise} - List of tenant's bookings
 */
const getTenantBookings = async (tenantId) => {
  try {
    const response = await api.get(`/tenant/${tenantId}`);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get room bookings
 * @param {number} roomId - Room ID
 * @returns {Promise} - List of room bookings
 */
const getRoomBookings = async (roomId) => {
  try {
    const response = await api.get(`/room/${roomId}`);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get booking availability for a room
 * @param {number} roomId - Room ID
 * @param {Date} startDate - Start date
 * @param {Date} endDate - End date
 * @returns {Promise} - Availability status
 */
const checkRoomAvailability = async (roomId, startDate, endDate) => {
  try {
    const params = {
      start_date: startDate,
      end_date: endDate
    };
    const response = await api.get(`/room/${roomId}/availability`, { params });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

const bookingService = {
  getBookings,
  getBookingById,
  createBooking,
  updateBookingStatus,
  cancelBooking,
  getTenantBookings,
  getRoomBookings,
  checkRoomAvailability
};

export default bookingService;

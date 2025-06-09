import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';

// Create axios instance for analytics-related API calls
const api = axios.create({
  baseURL: `${API_BASE_URL}/v1/analytics`,
  headers: {
    'Content-Type': 'application/json'
  }
});

/**
 * Get dashboard statistics
 * @returns {Promise} - Dashboard statistics data
 */
const getDashboardStats = async () => {
  try {
    const response = await api.get('/dashboard');
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get revenue data
 * @param {string} timeRange - Time range for data (e.g., '30days', '3months')
 * @returns {Promise} - Revenue data
 */
const getRevenueData = async (timeRange = '6months') => {
  try {
    const response = await api.get('/revenue', { params: { timeRange } });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get occupancy data
 * @param {string} timeRange - Time range for data (e.g., '30days', '3months')
 * @returns {Promise} - Occupancy data
 */
const getOccupancyData = async (timeRange = '6months') => {
  try {
    const response = await api.get('/occupancy', { params: { timeRange } });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get booking statistics
 * @param {string} timeRange - Time range for data (e.g., '30days', '3months')
 * @returns {Promise} - Booking statistics
 */
const getBookingStats = async (timeRange = '6months') => {
  try {
    const response = await api.get('/bookings', { params: { timeRange } });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get tenant statistics
 * @returns {Promise} - Tenant statistics
 */
const getTenantStats = async () => {
  try {
    const response = await api.get('/tenants');
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get room type distribution
 * @returns {Promise} - Room type distribution data
 */
const getRoomTypeDistribution = async () => {
  try {
    const response = await api.get('/rooms/distribution');
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get pending approvals count
 * @returns {Promise} - Pending approvals statistics
 */
const getPendingApprovals = async () => {
  try {
    const response = await api.get('/pending-approvals');
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get issue statistics
 * @param {string} timeRange - Time range for data (e.g., '30days', '3months')
 * @returns {Promise} - Issue statistics
 */
const getIssueStats = async (timeRange = '6months') => {
  try {
    const response = await api.get('/issues', { params: { timeRange } });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

const analyticsService = {
  getDashboardStats,
  getRevenueData,
  getOccupancyData,
  getBookingStats,
  getTenantStats,
  getRoomTypeDistribution,
  getPendingApprovals,
  getIssueStats
};

export default analyticsService;

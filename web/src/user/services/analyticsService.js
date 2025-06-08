import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import authService from './authService';

const API_URL = `${API_BASE_URL}/v1/analytics`;

/**
 * Service for handling analytics operations for admin dashboard
 */
const analyticsService = {
  /**
   * Get dashboard summary statistics
   * @returns {Promise<Object>} Dashboard summary data
   */
  getDashboardSummary: async () => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/dashboard-summary`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching dashboard summary:', error);
      throw error.response?.data || { message: 'Failed to fetch dashboard summary' };
    }
  },

  /**
   * Get revenue analytics
   * @param {Object} params - Query parameters (timeRange, startDate, endDate)
   * @returns {Promise<Object>} Revenue data
   */
  getRevenueAnalytics: async (params = {}) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` }, params };
      
      const response = await axios.get(`${API_URL}/revenue`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching revenue analytics:', error);
      throw error.response?.data || { message: 'Failed to fetch revenue analytics' };
    }
  },

  /**
   * Get occupancy analytics
   * @param {Object} params - Query parameters (timeRange, startDate, endDate)
   * @returns {Promise<Object>} Occupancy data
   */
  getOccupancyAnalytics: async (params = {}) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` }, params };
      
      const response = await axios.get(`${API_URL}/occupancy`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching occupancy analytics:', error);
      throw error.response?.data || { message: 'Failed to fetch occupancy analytics' };
    }
  },

  /**
   * Get booking trends analytics
   * @param {Object} params - Query parameters (timeRange, startDate, endDate)
   * @returns {Promise<Object>} Booking trends data
   */
  getBookingTrends: async (params = {}) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` }, params };
      
      const response = await axios.get(`${API_URL}/booking-trends`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching booking trends:', error);
      throw error.response?.data || { message: 'Failed to fetch booking trends' };
    }
  },

  /**
   * Get revenue forecasting
   * @param {Object} params - Query parameters (months)
   * @returns {Promise<Object>} Forecast data
   */
  getRevenueForecast: async (params = {}) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` }, params };
      
      const response = await axios.get(`${API_URL}/revenue-forecast`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching revenue forecast:', error);
      throw error.response?.data || { message: 'Failed to fetch revenue forecast' };
    }
  },

  /**
   * Get popular rooms analytics
   * @param {Object} params - Query parameters
   * @returns {Promise<Object>} Popular rooms data
   */
  getPopularRooms: async (params = {}) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` }, params };
      
      const response = await axios.get(`${API_URL}/popular-rooms`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching popular rooms:', error);
      throw error.response?.data || { message: 'Failed to fetch popular rooms data' };
    }
  },

  /**
   * Get tenant demographics analytics
   * @returns {Promise<Object>} Demographics data
   */
  getTenantDemographics: async () => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/tenant-demographics`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching tenant demographics:', error);
      throw error.response?.data || { message: 'Failed to fetch tenant demographics' };
    }
  }
};

export default analyticsService;

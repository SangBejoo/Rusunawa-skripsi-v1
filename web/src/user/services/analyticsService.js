import api from '../utils/apiClient';

/**
 * Analytics Service
 * Handles all analytics and dashboard-related API operations
 */
const analyticsService = {
  // ===================================================================
  // DASHBOARD ANALYTICS
  // ===================================================================

  /**
   * Get dashboard summary analytics
   * @param {string} timeRange - Time range for analytics (optional)
   * @returns {Promise<Object>} Dashboard summary data
   */
  getDashboardSummary: async (timeRange = '30d') => {
    try {
      const response = await api.get('/analytics/dashboard-summary', {
        params: { time_range: timeRange }
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch dashboard summary');
    }
  },

  // ===================================================================
  // OCCUPANCY & REVENUE ANALYTICS
  // ===================================================================

  /**
   * Get occupancy analytics
   * @param {string} period - Time period (default: '30d')
   * @returns {Promise<Object>} Occupancy analytics data
   */
  getOccupancyAnalytics: async (period = '30d') => {
    try {
      const response = await api.get(`/analytics/occupancy?period=${period}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch occupancy analytics');
    }
  },

  /**
   * Get revenue analytics
   * @param {string} period - Time period (default: '30d')
   * @returns {Promise<Object>} Revenue analytics data
   */
  getRevenueAnalytics: async (period = '30d') => {
    try {
      const response = await api.get(`/analytics/revenue?period=${period}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch revenue analytics');
    }
  },

  /**
   * Get revenue forecast
   * @param {number} months - Number of months to forecast (default: 6)
   * @returns {Promise<Object>} Revenue forecast data
   */
  getRevenueForecast: async (months = 6) => {
    try {
      const response = await api.get(`/analytics/revenue-forecast?months=${months}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch revenue forecast');
    }
  },

  // ===================================================================
  // BOOKING & TENANT ANALYTICS
  // ===================================================================

  /**
   * Get booking trends
   * @param {string} period - Time period (default: '30d')
   * @returns {Promise<Object>} Booking trends data
   */
  getBookingTrends: async (period = '30d') => {
    try {
      const response = await api.get(`/analytics/booking-trends?period=${period}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch booking trends');
    }
  },

  /**
   * Get booking statistics for dashboard
   * @param {string} period - Time period (default: '30d')
   * @returns {Promise<Object>} Booking statistics
   */
  getBookingStatistics: async (period = '30d') => {
    try {
      const response = await api.get(`/analytics/booking-trends?period=${period}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch booking statistics');
    }
  },

  /**
   * Get tenant demographics
   * @returns {Promise<Object>} Tenant demographics data
   */
  getTenantDemographics: async () => {
    try {
      const response = await api.get('/analytics/tenant-demographics');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch tenant demographics');
    }
  },

  // ===================================================================
  // ROOM ANALYTICS
  // ===================================================================

  /**
   * Get popular rooms
   * @param {number} limit - Number of rooms to return (default: 10)
   * @returns {Promise<Object>} Popular rooms data
   */
  getPopularRooms: async (limit = 10) => {
    try {
      const response = await api.get(`/analytics/popular-rooms?limit=${limit}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch popular rooms');
    }
  }
};

export default analyticsService;

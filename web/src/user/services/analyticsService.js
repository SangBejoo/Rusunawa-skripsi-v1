import api from '../utils/apiClient';

const analyticsService = {
  /**
   * Get dashboard summary analytics
   */
  getDashboardSummary: async () => {
    try {
      const response = await api.get('/analytics/dashboard-summary');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch dashboard summary');
    }
  },

  /**
   * Get occupancy analytics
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
   * Get booking trends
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
   * Get tenant demographics
   */
  getTenantDemographics: async () => {
    try {
      const response = await api.get('/analytics/tenant-demographics');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch tenant demographics');
    }
  },

  /**
   * Get popular rooms
   */
  getPopularRooms: async (limit = 10) => {
    try {
      const response = await api.get(`/analytics/popular-rooms?limit=${limit}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch popular rooms');
    }
  },

  /**
   * Get revenue forecast
   */
  getRevenueForecast: async (months = 6) => {
    try {
      const response = await api.get(`/analytics/revenue-forecast?months=${months}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch revenue forecast');
    }
  }
};

export default analyticsService;

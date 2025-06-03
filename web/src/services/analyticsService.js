import api from '../utils/api';

/**
 * Analytics Service - Provides methods to interact with analytics endpoints
 */
class AnalyticsService {
  /**
   * Get dashboard summary data
   * @param {string} timeRange - Time range for the dashboard data (today, this_week, this_month, this_year)
   * @returns {Promise} - Promise with dashboard summary data
   */
  async getDashboardSummary(timeRange = 'today') {
    try {
      const response = await api.get('/v1/analytics/dashboard-summary', {
        params: { time_range: timeRange }
      });
      return response.data;
    } catch (error) {
      console.error('Error fetching dashboard summary:', error);
      throw error;
    }
  }

  /**
   * Get revenue analytics data
   * @param {Date} startDate - Start date for analytics
   * @param {Date} endDate - End date for analytics
   * @param {string} groupBy - How to group the data (daily, weekly, monthly, classification, tenant_type)
   * @param {boolean} includeUnpaid - Whether to include unpaid invoices in revenue
   * @returns {Promise} - Promise with revenue analytics data
   */
  async getRevenueAnalytics(startDate, endDate, groupBy = 'monthly', includeUnpaid = false) {
    try {
      const response = await api.get('/v1/analytics/revenue', {
        params: {
          start_date: startDate.toISOString(),
          end_date: endDate.toISOString(),
          group_by: groupBy,
          include_unpaid: includeUnpaid
        }
      });
      return response.data;
    } catch (error) {
      console.error('Error fetching revenue analytics:', error);
      throw error;
    }
  }

  /**
   * Get occupancy analytics data
   * @param {Date} startDate - Start date for analytics
   * @param {Date} endDate - End date for analytics
   * @param {string} groupBy - How to group the data (daily, weekly, monthly, classification)
   * @returns {Promise} - Promise with occupancy analytics data
   */
  async getOccupancyAnalytics(startDate, endDate, groupBy = 'monthly') {
    try {
      const response = await api.get('/v1/analytics/occupancy', {
        params: {
          start_date: startDate.toISOString(),
          end_date: endDate.toISOString(),
          group_by: groupBy
        }
      });
      return response.data;
    } catch (error) {
      console.error('Error fetching occupancy analytics:', error);
      throw error;
    }
  }

  /**
   * Get booking trends analytics data
   * @param {Date} startDate - Start date for analytics
   * @param {Date} endDate - End date for analytics
   * @param {string} groupBy - How to group the data (daily, weekly, monthly, tenant_type)
   * @returns {Promise} - Promise with booking trends analytics data
   */
  async getBookingTrends(startDate, endDate, groupBy = 'monthly') {
    try {
      const response = await api.get('/v1/analytics/booking-trends', {
        params: {
          start_date: startDate.toISOString(),
          end_date: endDate.toISOString(),
          group_by: groupBy
        }
      });
      return response.data;
    } catch (error) {
      console.error('Error fetching booking trends:', error);
      throw error;
    }
  }

  /**
   * Get revenue forecasting data
   * @param {number} forecastMonths - Number of months to forecast (1-12)
   * @param {Date} startFrom - Start date for forecasting (default: current date)
   * @returns {Promise} - Promise with revenue forecasting data
   */
  async getRevenueForecasting(forecastMonths = 3, startFrom = new Date()) {
    try {
      const response = await api.get('/v1/analytics/revenue-forecasting', {
        params: {
          forecast_months: forecastMonths,
          start_from: startFrom.toISOString()
        }
      });
      return response.data;
    } catch (error) {
      console.error('Error fetching revenue forecasting:', error);
      throw error;
    }
  }

  /**
   * Get popular rooms analytics data
   * @param {Date} startDate - Start date for analytics
   * @param {Date} endDate - End date for analytics
   * @param {number} limit - Maximum number of rooms to return
   * @returns {Promise} - Promise with popular rooms analytics data
   */
  async getPopularRooms(startDate, endDate, limit = 10) {
    try {
      const response = await api.get('/v1/analytics/popular-rooms', {
        params: {
          start_date: startDate.toISOString(),
          end_date: endDate.toISOString(),
          limit: limit
        }
      });
      return response.data;
    } catch (error) {
      console.error('Error fetching popular rooms:', error);
      throw error;
    }
  }

  /**
   * Get tenant demographics data
   * @param {Date} startDate - Start date for analytics
   * @param {Date} endDate - End date for analytics
   * @returns {Promise} - Promise with tenant demographics data
   */
  async getTenantDemographics(startDate, endDate) {
    try {
      const response = await api.get('/v1/analytics/tenant-demographics', {
        params: {
          start_date: startDate.toISOString(),
          end_date: endDate.toISOString()
        }
      });
      return response.data;
    } catch (error) {
      console.error('Error fetching tenant demographics:', error);
      throw error;
    }
  }
}

const analyticsService = new AnalyticsService();
export default analyticsService;

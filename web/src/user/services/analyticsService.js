import api from '../utils/apiClient';

/**
 * Analytics Service
 * Handles all analytics and dashboard-related API operations
 * Updated to match backend gRPC-Gateway endpoints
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
  getDashboardSummary: async (timeRange = 'today') => {
    try {
      const response = await api.get('/analytics/dashboard-summary', {
        params: { time_range: timeRange }
      });
      return response.data;
    } catch (error) {
      console.error('Dashboard summary error:', error);
      throw new Error(error.message || 'Failed to fetch dashboard summary');
    }
  },
  // ===================================================================
  // OCCUPANCY & REVENUE ANALYTICS
  // ===================================================================

  /**
   * Get occupancy analytics
   * @param {string} period - Time period (7d, 30d, 90d, 365d)
   * @param {string} groupBy - Group by option (daily, weekly, monthly, classification)
   * @returns {Promise<Object>} Occupancy analytics data
   */
  getOccupancyAnalytics: async (period = '30d', groupBy = 'monthly') => {
    try {
      // Convert period to date range
      const { startDate, endDate } = convertPeriodToDateRange(period);
      
      const response = await api.get('/analytics/occupancy', {
        params: {
          start_date: startDate,
          end_date: endDate,
          group_by: groupBy
        }
      });
      return response.data;
    } catch (error) {
      console.error('Occupancy analytics error:', error);
      throw new Error(error.message || 'Failed to fetch occupancy analytics');
    }
  },

  /**
   * Get revenue analytics
   * @param {string} period - Time period (7d, 30d, 90d, 365d)
   * @param {string} groupBy - Group by option (daily, weekly, monthly, classification, tenant_type)
   * @param {boolean} includeUnpaid - Include unpaid revenues
   * @returns {Promise<Object>} Revenue analytics data
   */
  getRevenueAnalytics: async (period = '30d', groupBy = 'monthly', includeUnpaid = false) => {
    try {
      // Convert period to date range
      const { startDate, endDate } = convertPeriodToDateRange(period);
      
      const response = await api.get('/analytics/revenue', {
        params: {
          start_date: startDate,
          end_date: endDate,
          group_by: groupBy,
          include_unpaid: includeUnpaid
        }
      });
      return response.data;
    } catch (error) {
      console.error('Revenue analytics error:', error);
      throw new Error(error.message || 'Failed to fetch revenue analytics');
    }
  },
  /**
   * Get revenue forecast
   * @param {number} months - Number of months to forecast (default: 6)
   * @returns {Promise<Object>} Revenue forecast data
   */  getRevenueForecast: async (months = 6, options = {}) => {
    try {
      const response = await api.get('/analytics/revenue-forecast', {
        params: { 
          forecast_months: months,
          start_from: new Date().toISOString()
        }
      });
      return response.data;
    } catch (error) {
      console.error('Revenue forecast error:', error);
      
      // Handle specific forecast errors more gracefully
      const errorMessage = error.response?.data?.message || error.message || 'Failed to fetch revenue forecast';
      
      // Check for specific forecast-related errors
      if (errorMessage.includes('insufficient historical data') || 
          errorMessage.includes('not enough data') ||
          errorMessage.includes('minimum data required')) {
        
        // If fallback is enabled, return mock data for demonstration
        if (options.enableFallback) {
          console.warn('Using fallback forecast data due to insufficient historical data');
          return analyticsService.generateFallbackForecast(months);
        }
        
        throw new Error('insufficient historical data for forecasting');
      }
      
      throw new Error(errorMessage);
    }
  },

  /**
   * Generate fallback forecast data when historical data is insufficient
   * @param {number} months - Number of months to forecast
   * @returns {Object} Mock forecast data structure
   */
  generateFallbackForecast: (months = 6) => {
    const baseRevenue = 2500000; // Base monthly revenue
    const growth = 0.05; // 5% monthly growth
    const variance = 0.15; // 15% variance for realism
    
    const forecast = [];
    const currentDate = new Date();
    
    for (let i = 1; i <= months; i++) {
      const futureDate = new Date(currentDate);
      futureDate.setMonth(currentDate.getMonth() + i);
      
      // Calculate forecast with growth and some randomness
      const trendRevenue = baseRevenue * Math.pow(1 + growth, i);
      const randomFactor = 1 + (Math.random() - 0.5) * variance;
      const forecastedRevenue = trendRevenue * randomFactor;
      
      // Calculate confidence intervals (±20%)
      const confidenceLow = forecastedRevenue * 0.8;
      const confidenceHigh = forecastedRevenue * 1.2;
      
      forecast.push({
        period: `${futureDate.getFullYear()}-${String(futureDate.getMonth() + 1).padStart(2, '0')}`,
        forecasted_revenue: Math.round(forecastedRevenue),
        confidence_low: Math.round(confidenceLow),
        confidence_high: Math.round(confidenceHigh)
      });
    }
    
    return {
      forecast: forecast,
      model_type: 'fallback_linear_trend',
      accuracy_score: 0.6, // Lower accuracy for fallback
      status: {
        status: 'success',
        message: 'Forecast generated using fallback model due to limited historical data'
      }
    };
  },
  // ===================================================================
  // BOOKING & TENANT ANALYTICS
  // ===================================================================

  /**
   * Get booking trends
   * @param {string} period - Time period (7d, 30d, 90d, 365d)
   * @param {string} groupBy - Group by option (daily, weekly, monthly, tenant_type)
   * @returns {Promise<Object>} Booking trends data
   */
  getBookingTrends: async (period = '30d', groupBy = 'monthly') => {
    try {
      // Convert period to date range
      const { startDate, endDate } = convertPeriodToDateRange(period);
      
      const response = await api.get('/analytics/booking-trends', {
        params: {
          start_date: startDate,
          end_date: endDate,
          group_by: groupBy
        }
      });
      return response.data;
    } catch (error) {
      console.error('Booking trends error:', error);
      throw new Error(error.message || 'Failed to fetch booking trends');
    }
  },

  /**
   * Get booking statistics for dashboard
   * @param {string} period - Time period (7d, 30d, 90d, 365d)
   * @returns {Promise<Object>} Booking statistics
   */
  getBookingStatistics: async (period = '30d') => {
    try {
      return await analyticsService.getBookingTrends(period);
    } catch (error) {
      console.error('Booking statistics error:', error);
      throw new Error(error.message || 'Failed to fetch booking statistics');
    }
  },

  /**
   * Get tenant demographics
   * @param {string} period - Time period (7d, 30d, 90d, 365d) - optional
   * @returns {Promise<Object>} Tenant demographics data
   */
  getTenantDemographics: async (period = '365d') => {
    try {
      // Convert period to date range
      const { startDate, endDate } = convertPeriodToDateRange(period);
      
      const response = await api.get('/analytics/tenant-demographics', {
        params: {
          start_date: startDate,
          end_date: endDate
        }
      });
      return response.data;
    } catch (error) {
      console.error('Tenant demographics error:', error);
      throw new Error(error.message || 'Failed to fetch tenant demographics');
    }
  },  // ===================================================================
  // ROOM ANALYTICS
  // ===================================================================

  /**
   * Get popular rooms
   * @param {number} limit - Number of rooms to return (default: 10)
   * @param {string} period - Time period (7d, 30d, 90d, 365d)
   * @returns {Promise<Object>} Popular rooms data
   */
  getPopularRooms: async (limit = 10, period = '30d') => {
    try {
      // Convert period to date range
      const { startDate, endDate } = convertPeriodToDateRange(period);
      
      const response = await api.get('/analytics/popular-rooms', {
        params: {
          start_date: startDate,
          end_date: endDate,
          limit: limit
        }
      });
      return response.data;
    } catch (error) {
      console.error('Popular rooms error:', error);
      throw new Error(error.message || 'Failed to fetch popular rooms');
    }
  }
};

/**
 * Helper function to convert period strings to date ranges
 * @param {string} period - Period string (7d, 30d, 90d, 365d)
 * @returns {Object} Object with startDate and endDate in ISO format
 */
const convertPeriodToDateRange = (period) => {
  const endDate = new Date();
  const startDate = new Date();
  
  switch (period) {
    case '7d':
      startDate.setDate(endDate.getDate() - 7);
      break;
    case '30d':
      startDate.setDate(endDate.getDate() - 30);
      break;
    case '90d':
      startDate.setDate(endDate.getDate() - 90);
      break;
    case '365d':
      startDate.setFullYear(endDate.getFullYear() - 1);
      break;
    default:
      startDate.setDate(endDate.getDate() - 30); // Default to 30 days
  }
  
  return {
    startDate: startDate.toISOString(),
    endDate: endDate.toISOString()
  };
};

export default analyticsService;

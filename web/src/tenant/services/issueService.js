import axios from 'axios';
import { API_URL, getAuthHeader } from '../utils/apiConfig';

const issueService = {
  /**
   * Report a new issue
   * @param {FormData} formData - The issue form data
   * @returns {Promise<Object>} The report response
   */
  reportIssue: async (formData) => {
    try {
      const response = await axios.post(
        `${API_URL}/issues`,
        formData,
        {
          headers: {
            ...getAuthHeader(),
            'Content-Type': 'multipart/form-data'
          }
        }
      );
      return response.data;
    } catch (error) {
      console.error('Error reporting issue:', error);
      throw error.response?.data || { message: 'Failed to report issue' };
    }
  },

  /**
   * Get issue details
   * @param {number} issueId - The issue ID
   * @returns {Promise<Object>} The issue details
   */
  getIssue: async (issueId) => {
    try {
      const response = await axios.get(
        `${API_URL}/issues/${issueId}`,
        { headers: getAuthHeader() }
      );
      return response.data;
    } catch (error) {
      console.error('Error fetching issue:', error);
      throw error.response?.data || { message: 'Failed to fetch issue' };
    }
  },

  /**
   * Get tenant issues
   * @param {number} tenantId - The tenant ID
   * @returns {Promise<Object>} The tenant issues
   */
  getTenantIssues: async (tenantId) => {
    try {
      const response = await axios.get(
        `${API_URL}/tenants/${tenantId}/issues`,
        { headers: getAuthHeader() }
      );
      return response.data;
    } catch (error) {
      console.error('Error fetching tenant issues:', error);
      throw error.response?.data || { message: 'Failed to fetch tenant issues' };
    }
  },

  /**
   * Get issues with optional filters
   * @param {Object} params - Query parameters
   * @returns {Promise<Object>} The filtered issues
   */
  getIssues: async (params = {}) => {
    try {
      const response = await axios.get(
        `${API_URL}/issues`,
        { 
          headers: getAuthHeader(),
          params
        }
      );
      return response.data;
    } catch (error) {
      console.error('Error fetching issues:', error);
      throw error.response?.data || { message: 'Failed to fetch issues' };
    }
  },

  /**
   * Update issue status
   * @param {number} issueId - The issue ID
   * @param {string} status - The new status
   * @returns {Promise<Object>} The update response
   */
  updateIssueStatus: async (issueId, status) => {
    try {
      const response = await axios.put(
        `${API_URL}/issues/${issueId}/status`,
        { status },
        { headers: getAuthHeader() }
      );
      return response.data;
    } catch (error) {
      console.error('Error updating issue status:', error);
      throw error.response?.data || { message: 'Failed to update issue status' };
    }
  },
  
  /**
   * Get issue image URL
   * @param {number} issueId - The issue ID
   * @returns {string} The issue image URL
   */
  getIssueImageUrl: (issueId) => {
    return `${API_URL}/issues/${issueId}/image`;
  }
};

export default issueService;

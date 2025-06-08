import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import authService from './authService';

const API_URL = `${API_BASE_URL}/v1/issues`;

/**
 * Service for handling issue management operations for admin
 */
const issueService = {
  /**
   * Get a list of issues with optional filtering
   * @param {Object} params - Query parameters for filtering
   * @returns {Promise<Object>} The issues response
   */
  getIssues: async (params = {}) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` }, params };
      
      const response = await axios.get(API_URL, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching issues:', error);
      throw error.response?.data || { message: 'Failed to fetch issues' };
    }
  },

  /**
   * Get issue details by ID
   * @param {number} issueId - The issue ID
   * @returns {Promise<Object>} The issue details
   */
  getIssue: async (issueId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/${issueId}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching issue ${issueId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch issue details' };
    }
  },

  /**
   * Update an issue's status
   * @param {number} issueId - The issue ID
   * @param {string} status - The new status
   * @returns {Promise<Object>} The updated issue
   */
  updateIssueStatus: async (issueId, status) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.put(`${API_URL}/${issueId}/status`, { status }, config);
      return response.data;
    } catch (error) {
      console.error(`Error updating status for issue ${issueId}:`, error);
      throw error.response?.data || { message: 'Failed to update issue status' };
    }
  },

  /**
   * Get issue image
   * @param {number} issueId - The issue ID
   * @returns {Promise<Object>} Issue image data
   */
  getIssueImage: async (issueId) => {
    try {
      const token = authService.getToken();
      const config = { 
        headers: { Authorization: `Bearer ${token}` },
        responseType: 'arraybuffer'  // Important for image data
      };
      
      const response = await axios.get(`${API_URL}/${issueId}/image`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching image for issue ${issueId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch issue image' };
    }
  }
};

export default issueService;

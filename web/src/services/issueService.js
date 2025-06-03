import api from '../utils/api';

const issueService = {
  /**
   * Get all issues with pagination and filtering
   * @param {number} page - Page number
   * @param {number} limit - Items per page
   * @param {string} status - Filter by status (optional)
   * @param {string} search - Search by description (optional)
   * @returns {Promise<Object>} Issues list response
   */
  getIssues: async (page = 1, limit = 10, status = '', search = '') => {
    try {
      const params = {
        page,
        limit,
        ...(status && { status }),
        ...(search && { search })
      };
      
      return await api.issues.getAll(params);
    } catch (error) {
      console.error('Error in getIssues:', error);
      throw error;
    }
  },
  
  /**
   * Get a single issue by ID
   * @param {string|number} issueId - Issue ID
   * @returns {Promise<Object>} Issue details response
   */
  getIssue: async (issueId) => {
    try {
      return await api.issues.getById(issueId);
    } catch (error) {
      console.error(`Error in getIssue(${issueId}):`, error);
      throw error;
    }
  },
  
  /**
   * Create a new issue
   * @param {Object} issueData - Issue data to create
   * @returns {Promise<Object>} Created issue response
   */
  createIssue: async (issueData) => {
    try {
      return await api.issues.create(issueData);
    } catch (error) {
      console.error(`Error in createIssue:`, error);
      throw error;
    }
  },
  
  /**
   * Update issue status
   * @param {string|number} issueId - Issue ID
   * @param {string} status - New status
   * @param {string} comment - Optional comment
   * @returns {Promise<Object>} Update status response
   */
  updateIssueStatus: async (issueId, status, comment = '') => {
    try {
      return await api.issues.updateStatus(issueId, status, comment);
    } catch (error) {
      console.error(`Error in updateIssueStatus(${issueId}, ${status}):`, error);
      throw error;
    }
  },
  
  /**
   * Add a comment to an issue
   * @param {string|number} issueId - Issue ID
   * @param {string} comment - Comment text
   * @returns {Promise<Object>} Comment addition response
   */
  addIssueComment: async (issueId, comment) => {
    try {
      return await api.issues.addComment(issueId, comment);
    } catch (error) {
      console.error(`Error in addIssueComment(${issueId}):`, error);
      throw error;
    }
  }
};

export default issueService;

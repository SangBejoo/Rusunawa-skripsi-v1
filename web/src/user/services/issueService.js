import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import { createApiClient, handleApiError } from '../utils/apiHelper';

// Create API client
const api = createApiClient();

/**
 * Get all issues with optional filtering
 * @param {Object} params - Query parameters for filtering
 * @returns {Promise} - List of issues
 */
const getIssues = async (params = {}) => {
  try {
    const response = await api.get('/issues', { params });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Get issue by ID
 * @param {number} id - Issue ID
 * @returns {Promise} - Issue details
 */
const getIssueById = async (id) => {
  try {
    const response = await api.get(`/issues/${id}`);
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Create new issue
 * @param {Object} issueData - Issue data
 * @returns {Promise} - Created issue data
 */
const createIssue = async (issueData) => {
  try {
    const response = await api.post('/issues', issueData);
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Update issue status
 * @param {number} id - Issue ID
 * @param {string} status - New issue status
 * @param {string} comment - Optional status change comment
 * @returns {Promise} - Updated issue data
 */
const updateIssueStatus = async (id, status, comment = '') => {
  try {
    const response = await api.put(`/issues/${id}/status`, { status, comment });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Add comment to issue
 * @param {number} issueId - Issue ID
 * @param {string} content - Comment content
 * @returns {Promise} - Added comment data
 */
const addComment = async (issueId, content) => {
  try {
    const response = await api.post(`/issues/${issueId}/comments`, { content });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Upload issue image
 * @param {number} issueId - Issue ID
 * @param {File} imageFile - Image file
 * @returns {Promise} - Upload response
 */
const uploadIssueImage = async (issueId, imageFile) => {
  try {
    const formData = new FormData();
    formData.append('image', imageFile);
    
    const response = await api.post(`/issues/${issueId}/images`, formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    });
    
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Get tenant issues
 * @param {number} tenantId - Tenant ID
 * @returns {Promise} - List of tenant's issues
 */
const getTenantIssues = async (tenantId, params = {}) => {
  try {
    const response = await api.get(`/tenants/${tenantId}/issues`, { params });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Get room issues
 * @param {number} roomId - Room ID
 * @returns {Promise} - List of room issues
 */
const getRoomIssues = async (roomId, params = {}) => {
  try {
    const response = await api.get(`/rooms/${roomId}/issues`, { params });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Get issue categories
 * @returns {Promise} - List of issue categories
 */
const getIssueCategories = async () => {
  try {
    const response = await api.get('/issues/categories');
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Delete an issue (admin only)
 * @param {number} issueId - Issue ID
 * @returns {Promise} - Deletion response
 */
const deleteIssue = async (issueId) => {
  try {
    const response = await api.delete(`/issues/${issueId}`);
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

const issueService = {
  getIssues,
  getIssueById,
  createIssue,
  updateIssueStatus,
  addComment,
  uploadIssueImage,
  getTenantIssues,
  getRoomIssues,
  getIssueCategories,
  deleteIssue
};

export default issueService;

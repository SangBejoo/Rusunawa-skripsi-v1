import api from '../utils/apiClient';

const issueService = {
  /**
   * Get all issues with pagination and filters
   */
  getIssues: async (params = {}) => {
    try {
      const response = await api.get('/issues', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch issues');
    }
  },

  /**
   * Get issue by ID
   */
  getIssueById: async (issueId) => {
    try {
      const response = await api.get(`/issues/${issueId}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch issue details');
    }
  },

  /**
   * Create new issue
   */
  createIssue: async (issueData) => {
    try {
      const response = await api.post('/issues', issueData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to create issue');
    }
  },

  /**
   * Update issue
   */
  updateIssue: async (issueId, issueData) => {
    try {
      const response = await api.put(`/issues/${issueId}`, issueData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update issue');
    }
  },

  /**
   * Update issue status
   */
  updateIssueStatus: async (issueId, statusData) => {
    try {
      const response = await api.put(`/issues/${issueId}/status`, statusData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update issue status');
    }
  },
  /**
   * Assign issue to user
   * NOTE: This endpoint is not implemented yet in the backend
   */
  assignIssue: async (issueId, assignmentData) => {
    try {
      // TEMPORARILY DISABLED - Backend doesn't support assignee system yet
      throw new Error('Assignee system is not implemented in the backend yet. Please use status updates instead.');
      
      // This would be the correct implementation when backend supports it:
      // const response = await api.post(`/issues/${issueId}/assign`, assignmentData);
      // return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to assign issue');
    }
  },

  /**
   * Add comment to issue
   */
  addIssueComment: async (issueId, commentData) => {
    try {
      const response = await api.post(`/issues/${issueId}/comments`, commentData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to add comment');
    }
  },

  /**
   * Upload issue image
   * @param {number} issueId - Issue ID
   * @param {File} imageFile - Image file
   * @returns {Promise} - Upload response
   */
  uploadIssueImage: async (issueId, imageFile) => {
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
      throw new Error(error.message || 'Failed to upload issue image');
    }
  },

  /**
   * Get tenant issues
   * @param {number} tenantId - Tenant ID
   * @returns {Promise} - List of tenant's issues
   */
  getTenantIssues: async (tenantId, params = {}) => {
    try {
      const response = await api.get(`/tenants/${tenantId}/issues`, { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch tenant issues');
    }
  },

  /**
   * Get open issues
   */
  getOpenIssues: async (params = {}) => {
    try {
      const response = await api.get('/issues/open', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch open issues');
    }
  },

  /**
   * Get issue categories
   */
  getIssueCategories: async () => {
    try {
      const response = await api.get('/issues/categories');
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch issue categories');
    }
  },

  /**
   * Get issue statistics
   */
  getIssueStatistics: async (period = '30d') => {
    try {
      const response = await api.get(`/issues/statistics?period=${period}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch issue statistics');
    }
  },

  /**
   * Close issue
   */
  closeIssue: async (issueId, closureData) => {
    try {
      const response = await api.post(`/issues/${issueId}/close`, closureData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to close issue');
    }
  },

  /**
   * Reopen issue
   */
  reopenIssue: async (issueId, reopenData) => {
    try {
      const response = await api.post(`/issues/${issueId}/reopen`, reopenData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to reopen issue');
    }
  },

  /**
   * Export issues
   */
  exportIssues: async (params = {}) => {
    try {
      const response = await api.get('/issues/export', { 
        params,
        responseType: 'blob'
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to export issues');
    }
  },  /**
   * Get issue image (base64 format)
   */
  getIssueImage: async (issueId) => {
    try {
      const response = await api.get(`/issues/${issueId}/image`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch issue image');
    }
  },

  /**
   * Get issue details (alias for getIssueById for consistency)
   */
  getIssueDetails: async (issueId) => {
    return issueService.getIssueById(issueId);
  },

  /**
   * Get issue comments (placeholder - not implemented in backend yet)
   */
  getIssueComments: async (issueId) => {
    // Return empty array for now since this endpoint is not yet implemented
    return { data: [] };
  },

  /**
   * Get issue attachments (placeholder - not implemented in backend yet)
   */
  getIssueAttachments: async (issueId) => {
    // Return empty array for now since this endpoint is not yet implemented
    return { data: [] };
  },

  /**
   * Get issue activity log (placeholder - not implemented in backend yet)
   */
  getIssueActivity: async (issueId) => {
    // Return empty array for now since this endpoint is not yet implemented
    return { data: [] };
  },

  /**
   * Get available assignees (placeholder - not implemented in backend yet)
   */
  getAvailableAssignees: async () => {
    // Return empty array for now since this endpoint is not yet implemented
    return { data: [] };
  },

  /**
   * Resolve issue (using status update endpoint)
   */
  resolveIssue: async (issueId, resolutionData) => {
    try {
      const response = await api.put(`/issues/${issueId}/status`, {
        status: 'resolved',
        ...resolutionData
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to resolve issue');
    }
  }
};

export default issueService;

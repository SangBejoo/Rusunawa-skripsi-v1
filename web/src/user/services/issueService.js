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
  },  /**
   * Create new issue (ReportIssue)
   */
  createIssue: async (issueData) => {
    try {      // Transform the frontend data to match the backend ReportIssueRequest format (snake_case)
      const payload = {
        tenant_id: issueData.tenantId,
        booking_id: issueData.bookingId || 0, // Set to 0 for general issues (not booking-specific)
        reported_by_user_id: issueData.reportedByUserId,
        description: issueData.description,
        priority: issueData.priority || "medium", // Use provided priority or default
        category: issueData.category || "general", // Use provided category or default
        estimated_resolution_hours: issueData.estimatedResolutionHours || 24, // Default estimation
        initial_attachments: []
      };
        // If there's a file, add it to initial_attachments
      if (issueData.fileName && issueData.content) {
        payload.initial_attachments.push({
          file_name: issueData.fileName,
          file_type: issueData.fileType || 'image/png',
          content: issueData.content, // Base64 string
          attachment_type: "evidence", // Default to evidence type for initial reports
          context_description: "Initial issue report attachment",
          is_primary: true
        });
      }
      
      const response = await api.post('/issues', payload);
      return response.data;
    } catch (error) {
      console.error('Create issue error:', error);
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
   */  updateIssueStatus: async (issueId, statusData) => {
    try {
      // Debug: Log the incoming statusData
      console.log('Incoming statusData:', statusData);
      
      // Validate and convert updatedBy to integer
      const updatedBy = parseInt(statusData.updatedBy);
      if (isNaN(updatedBy)) {
        throw new Error(`Invalid updatedBy value: ${statusData.updatedBy}. Expected a number.`);
      }
      
      // Transform camelCase to snake_case for API compatibility
      const payload = {
        issue_id: parseInt(issueId),
        status: statusData.status,
        notes: statusData.notes,
        updated_by: updatedBy,
        progress_percentage: parseInt(statusData.progressPercentage) || 0,
        progress_attachments: statusData.progressAttachments || []
      };
      
      // Add resolved_at if provided
      if (statusData.resolvedAt) {
        payload.resolved_at = statusData.resolvedAt;
      }
      
      console.log('Transformed status update payload:', payload);
      const response = await api.put(`/issues/${issueId}/status`, payload);
      return response.data;
    } catch (error) {
      console.error('Update issue status error:', error);
      throw new Error(error.message || 'Failed to update issue status');
    }
  },/**
   * Assign issue to user
   */
  assignIssue: async (issueId, assignmentData) => {
    try {
      const response = await api.put(`/issues/${issueId}/assign`, assignmentData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to assign issue');
    }
  },

  /**
   * Update issue priority
   */
  updateIssuePriority: async (issueId, priorityData) => {
    try {
      const response = await api.put(`/issues/${issueId}/priority`, priorityData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to update issue priority');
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
  },  /**
   * Get issue attachments - Multi-image flow implementation
   */
  getIssueAttachments: async (issueId, attachmentType = '') => {
    try {
      const url = attachmentType 
        ? `/issues/${issueId}/attachments?type=${attachmentType}`
        : `/issues/${issueId}/attachments`;
      
      const response = await api.get(url);
      return response.data;
    } catch (error) {
      console.error('Error fetching issue attachments:', error);
      throw error;
    }
  },
  /**
   * Upload issue attachment - Multi-image flow implementation
   */  uploadIssueAttachment: async (issueId, file, attachmentType, uploadedBy) => {
    try {
      console.log('uploadIssueAttachment called with:', {
        issueId,
        fileName: file.name,
        fileSize: file.size,
        fileType: file.type,
        attachmentType,
        uploadedBy
      });

      // Convert file to base64
      const base64Content = await new Promise((resolve, reject) => {
        const reader = new FileReader();
        reader.onload = () => {
          const base64 = reader.result.split(',')[1]; // Remove data:image/... prefix
          console.log('Base64 conversion successful, length:', base64.length);
          resolve(base64);
        };
        reader.onerror = reject;
        reader.readAsDataURL(file);
      });      const payload = {
        issue_id: issueId,
        file_name: file.name,
        file_type: file.type.split('/')[1], // e.g., 'png' from 'image/png'
        content: base64Content,
        attachment_type: attachmentType,
        uploaded_by: uploadedBy
      };

      console.log('Sending attachment payload:', {
        ...payload,
        content: `[BASE64 DATA - ${payload.content.length} chars]` // Don't log full base64
      });

      const response = await api.post(`/issues/${issueId}/attachments`, payload);
      console.log('Attachment upload response:', response.data);
      return response.data;
    } catch (error) {
      console.error('Error uploading attachment:', error);
      console.error('Error details:', error.response?.data);
      throw error;
    }
  },

  /**
   * Delete issue attachment
   */
  deleteIssueAttachment: async (issueId, attachmentId) => {
    try {
      const response = await api.delete(`/issues/${issueId}/attachments/${attachmentId}`);
      return response.data;
    } catch (error) {
      console.error('Error deleting attachment:', error);
      throw error;
    }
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
  },

  /**
   * Get individual attachment with content by attachment ID
   */
  getIssueAttachment: async (issueId, attachmentId) => {
    try {
      const response = await api.get(`/issues/${issueId}/attachments/${attachmentId}`);
      return response.data;
    } catch (error) {
      console.error('Error fetching individual attachment:', error);
      throw error;
    }
  },
};

export default issueService;

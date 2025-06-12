import api from '../utils/apiClient';

const documentService = {
  /**
   * Get tenant documents
   * @param {number} tenantId - Tenant ID
   * @param {Object} params - Query parameters
   * @returns {Promise} - List of tenant documents
   */
  getTenantDocuments: async (tenantId, params = {}) => {
    try {
      const response = await api.get(`/tenants/${tenantId}/documents`, { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch tenant documents');
    }
  },

  /**
   * Get document by ID
   * @param {number} documentId - Document ID
   * @returns {Promise} - Document details
   */
  getDocumentById: async (documentId) => {
    try {
      const response = await api.get(`/documents/${documentId}`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch document details');
    }
  },

  /**
   * Upload document
   * @param {number} tenantId - Tenant ID
   * @param {Object} documentData - Document metadata
   * @param {File} file - Document file
   * @returns {Promise} - Uploaded document data
   */
  uploadDocument: async (tenantId, documentData, file) => {
    try {
      const formData = new FormData();
      
      // Add document metadata
      Object.keys(documentData).forEach(key => {
        formData.append(key, documentData[key]);
      });
      
      // Add file
      formData.append('file', file);
      
      const response = await api.post(`/tenants/${tenantId}/documents`, formData, {
        headers: {
          'Content-Type': 'multipart/form-data'
        }
      });
      
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to upload document');
    }
  },

  /**
   * Approve document
   * @param {number} documentId - Document ID
   * @param {number} approverId - Approver user ID
   * @param {string} comment - Approval comment
   * @returns {Promise} - Approval response
   */
  approveDocument: async (documentId, approverId, comment = '') => {
    try {
      const response = await api.post(`/documents/${documentId}/approve`, { 
        approverId,
        approved: true,
        comment 
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to approve document');
    }
  },

  /**
   * Reject document
   * @param {number} documentId - Document ID
   * @param {number} approverId - Approver user ID
   * @param {string} reason - Rejection reason
   * @returns {Promise} - Rejection response
   */
  rejectDocument: async (documentId, approverId, reason) => {
    try {
      const response = await api.post(`/documents/${documentId}/reject`, { 
        approverId,
        approved: false,
        reason 
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to reject document');
    }
  },

  /**
   * Download document
   * @param {number} documentId - Document ID
   * @returns {Promise} - Binary document data
   */
  downloadDocument: async (documentId) => {
    try {
      const response = await api.get(`/documents/${documentId}/download`, {
        responseType: 'blob'
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to download document');
    }
  },

  /**
   * Get document types
   * @returns {Promise} - List of document types
   */
  getDocumentTypes: async () => {
    try {
      const response = await api.get(`/document-types`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch document types');
    }
  },

  /**
   * Get all documents
   * @param {Object} params - Query parameters
   * @returns {Promise} - List of documents
   */
  getAllDocuments: async (params = {}) => {
    try {
      const response = await api.get('/documents', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch documents');
    }
  },

  /**
   * Get pending documents
   * @param {Object} params - Query parameters
   * @returns {Promise} - List of pending documents
   */
  getPendingDocuments: async (params = {}) => {
    try {
      const response = await api.get('/documents/pending', { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch pending documents');
    }
  },

  /**
   * Get documents by status
   * @param {string} status - Document status
   * @param {Object} params - Query parameters
   * @returns {Promise} - List of documents
   */
  getDocumentsByStatus: async (status, params = {}) => {
    try {
      const response = await api.get(`/documents/by-status/${status}`, { params });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch documents by status');
    }
  },

  /**
   * Batch approve documents
   * @param {Array} documentIds - Array of document IDs
   * @param {string} comment - Approval comment
   * @returns {Promise} - Batch approval response
   */
  batchApproveDocuments: async (documentIds, comment = '') => {
    try {
      const response = await api.post('/documents/batch-approve', {
        document_ids: documentIds,
        comment
      });
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to batch approve documents');
    }
  },

  /**
   * Get document verification status
   * @param {number} documentId - Document ID
   * @returns {Promise} - Verification status
   */
  getDocumentVerification: async (documentId) => {
    try {
      const response = await api.get(`/documents/${documentId}/verify`);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to fetch document verification');
    }
  },

  /**
   * Review document
   * @param {number} documentId - Document ID
   * @param {Object} reviewData - Review data
   * @returns {Promise} - Review response
   */
  reviewDocument: async (documentId, reviewData) => {
    try {
      const response = await api.post(`/documents/${documentId}/review`, reviewData);
      return response.data;
    } catch (error) {
      throw new Error(error.message || 'Failed to review document');
    }
  }
};

export default documentService;

import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import { createApiClient, handleApiError } from '../utils/apiHelper';

// Create API client
const api = createApiClient();

/**
 * Get tenant documents
 * @param {number} tenantId - Tenant ID
 * @param {Object} params - Query parameters
 * @returns {Promise} - List of tenant documents
 */
const getTenantDocuments = async (tenantId, params = {}) => {
  try {
    const response = await api.get(`/tenants/${tenantId}/documents`, { params });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Get document by ID
 * @param {number} documentId - Document ID
 * @returns {Promise} - Document details
 */
const getDocumentById = async (documentId) => {
  try {
    const response = await api.get(`/documents/${documentId}`);
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Upload document
 * @param {number} tenantId - Tenant ID
 * @param {Object} documentData - Document metadata
 * @param {File} file - Document file
 * @returns {Promise} - Uploaded document data
 */
const uploadDocument = async (tenantId, documentData, file) => {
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
    throw handleApiError(error);
  }
};

/**
 * Approve document
 * @param {number} documentId - Document ID
 * @param {string} comment - Approval comment
 * @returns {Promise} - Approval response
 */
const approveDocument = async (documentId, comment = '') => {
  try {
    const response = await api.post(`/documents/${documentId}/approve`, { comment });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Reject document
 * @param {number} documentId - Document ID
 * @param {string} reason - Rejection reason
 * @returns {Promise} - Rejection response
 */
const rejectDocument = async (documentId, reason) => {
  try {
    const response = await api.post(`/documents/${documentId}/reject`, { reason });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Download document
 * @param {number} documentId - Document ID
 * @returns {Promise} - Binary document data
 */
const downloadDocument = async (documentId) => {
  try {
    const response = await api.get(`/documents/${documentId}/download`, {
      responseType: 'blob'
    });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Get document types
 * @returns {Promise} - List of document types
 */
const getDocumentTypes = async () => {
  try {
    const response = await api.get(`/document-types`);
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Get all documents
 * @param {Object} params - Query parameters
 * @returns {Promise} - List of documents
 */
const getAllDocuments = async (params = {}) => {
  try {
    const response = await api.get('/documents', { params });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

const documentService = {
  getTenantDocuments,
  getDocumentById,
  uploadDocument,
  approveDocument,
  rejectDocument,
  downloadDocument,
  getDocumentTypes,
  getAllDocuments
};

export default documentService;

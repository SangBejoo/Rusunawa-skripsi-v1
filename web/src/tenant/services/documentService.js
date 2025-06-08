import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import tenantAuthService from './tenantAuthService';

const API_URL = `${API_BASE_URL}/v1/documents`;

/**
 * Service for handling tenant document-related operations
 */
const documentService = {
  /**
   * Get all documents for the current tenant
   * @param {Object} params - Query parameters (documentType, page, limit)
   * @returns {Promise<Object>} The tenant's documents
   */
  getTenantDocuments: async (params = {}) => {
    try {
      // Get current tenant ID
      const tenant = tenantAuthService.getCurrentTenant();
      if (!tenant) {
        throw new Error('No authenticated tenant found');
      }
      
      // Add authorization header
      const token = tenantAuthService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(
        `${API_BASE_URL}/v1/tenants/${tenant.tenantId}/documents`, 
        { ...config, params }
      );
      
      return response.data;
    } catch (error) {
      console.error('Error fetching tenant documents:', error);
      throw error.response?.data || { message: 'Failed to fetch tenant documents' };
    }
  },

  /**
   * Get a specific document by ID
   * @param {number} documentId - The document ID
   * @returns {Promise<Object>} The document data
   */
  getDocument: async (documentId) => {
    try {
      // Add authorization header
      const token = tenantAuthService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/${documentId}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching document ${documentId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch document details' };
    }
  },

  /**
   * Upload a document for the current tenant
   * @param {Object} documentData - The document data including file content
   * @returns {Promise<Object>} The upload response
   */
  uploadDocument: async (documentData) => {
    try {
      // Get current tenant ID
      const tenant = tenantAuthService.getCurrentTenant();
      if (!tenant) {
        throw new Error('No authenticated tenant found');
      }
      
      // Add authorization header
      const token = tenantAuthService.getToken();
      const config = { 
        headers: { 
          Authorization: `Bearer ${token}`,
          'Content-Type': 'multipart/form-data'
        } 
      };
      
      // Prepare form data for file upload
      const formData = new FormData();
      Object.keys(documentData).forEach(key => {
        formData.append(key, documentData[key]);
      });
      
      const response = await axios.post(
        `${API_BASE_URL}/v1/tenants/${tenant.tenantId}/documents`,
        formData,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error('Error uploading document:', error);
      throw error.response?.data || { message: 'Failed to upload document' };
    }
  },

  /**
   * Delete a document
   * @param {number} documentId - The document ID
   * @returns {Promise<Object>} The deletion response
   */
  deleteDocument: async (documentId) => {
    try {
      // Add authorization header
      const token = tenantAuthService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.delete(`${API_URL}/${documentId}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error deleting document ${documentId}:`, error);
      throw error.response?.data || { message: 'Failed to delete document' };
    }
  },

  /**
   * Get document image content
   * @param {number} documentId - The document ID
   * @returns {Promise<Object>} The document image data
   */
  getDocumentImage: async (documentId) => {
    try {
      // Add authorization header if logged in
      const token = tenantAuthService.getToken();
      const config = { 
        headers: token ? { Authorization: `Bearer ${token}` } : {},
        responseType: 'arraybuffer'  // Important for image data
      };
      
      const response = await axios.get(
        `${API_URL}/${documentId}/image`,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error(`Error fetching image for document ${documentId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch document image' };
    }
  },

  /**
   * Sign a policy agreement
   * @param {Object} agreementData - The policy agreement data
   * @returns {Promise<Object>} The agreement response
   */
  signPolicyAgreement: async (agreementData) => {
    try {
      // Get current tenant ID
      const tenant = tenantAuthService.getCurrentTenant();
      if (!tenant) {
        throw new Error('No authenticated tenant found');
      }
      
      // Add authorization header
      const token = tenantAuthService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(
        `${API_BASE_URL}/v1/tenants/${tenant.tenantId}/policies/sign`,
        agreementData,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error('Error signing policy agreement:', error);
      throw error.response?.data || { message: 'Failed to sign policy agreement' };
    }
  }
};

export default documentService;

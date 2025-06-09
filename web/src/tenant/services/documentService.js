import axios from 'axios';
import { API_URL, getAuthHeader } from '../utils/apiConfig';

const documentService = {
  /**
   * Upload a document
   * @param {FormData} formData - The document form data
   * @returns {Promise<Object>} The upload response
   */
  uploadDocument: async (formData) => {
    try {
      const response = await axios.post(
        `${API_URL}/tenants/${formData.get('tenant_id')}/documents`,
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
      console.error('Error uploading document:', error);
      throw error.response?.data || { message: 'Failed to upload document' };
    }
  },

  /**
   * Get tenant documents
   * @param {number} tenantId - The tenant ID
   * @returns {Promise<Object>} The tenant documents
   */
  getTenantDocuments: async (tenantId) => {
    try {
      const response = await axios.get(
        `${API_URL}/tenants/${tenantId}/documents`,
        { headers: getAuthHeader() }
      );
      return response.data;
    } catch (error) {
      console.error('Error fetching tenant documents:', error);
      throw error.response?.data || { message: 'Failed to fetch tenant documents' };
    }
  },

  /**
   * Get document details
   * @param {number} documentId - The document ID
   * @returns {Promise<Object>} The document details
   */
  getDocument: async (documentId) => {
    try {
      const response = await axios.get(
        `${API_URL}/documents/${documentId}`,
        { headers: getAuthHeader() }
      );
      return response.data;
    } catch (error) {
      console.error('Error fetching document:', error);
      throw error.response?.data || { message: 'Failed to fetch document' };
    }
  },
  
  /**
   * Get document types
   * @returns {Promise<Object>} Available document types
   */
  getDocumentTypes: async () => {
    try {
      const response = await axios.get(
        `${API_URL}/document-types`,
        { headers: getAuthHeader() }
      );
      return response.data;
    } catch (error) {
      console.error('Error fetching document types:', error);
      throw error.response?.data || { message: 'Failed to fetch document types' };
    }
  },

  /**
   * Delete a document
   * @param {number} documentId - The document ID
   * @param {number} tenantId - The tenant ID
   * @returns {Promise<Object>} The delete response
   */
  deleteDocument: async (documentId, tenantId) => {
    try {
      const response = await axios.delete(
        `${API_URL}/documents/${documentId}`,
        { 
          headers: getAuthHeader(),
          data: { tenant_id: tenantId }
        }
      );
      return response.data;
    } catch (error) {
      console.error('Error deleting document:', error);
      throw error.response?.data || { message: 'Failed to delete document' };
    }
  },

  /**
   * Get document image URL
   * @param {number} documentId - The document ID
   * @returns {string} The document image URL
   */
  getDocumentImageUrl: (documentId) => {
    return `${API_URL}/documents/${documentId}/image`;
  },

  /**
   * Get document thumbnail URL
   * @param {number} documentId - The document ID
   * @returns {string} The document thumbnail URL
   */
  getDocumentThumbnailUrl: (documentId) => {
    return `${API_URL}/documents/${documentId}/thumbnail`;
  },
  
  /**
   * Get policies for tenant to sign
   * @returns {Promise<Object>} Available policies
   */
  getPolicies: async () => {
    try {
      const response = await axios.get(
        `${API_URL}/policies`,
        { headers: getAuthHeader() }
      );
      return response.data;
    } catch (error) {
      console.error('Error fetching policies:', error);
      throw error.response?.data || { message: 'Failed to fetch policies' };
    }
  },
  
  /**
   * Sign a policy agreement
   * @param {number} tenantId - The tenant ID
   * @param {string} policyId - The policy ID
   * @param {boolean} agreed - Whether tenant agreed to policy
   * @returns {Promise<Object>} The sign response
   */
  signPolicy: async (tenantId, policyId, agreed) => {
    try {
      const response = await axios.post(
        `${API_URL}/tenants/${tenantId}/policies/sign`,
        {
          tenant_id: tenantId,
          policy_id: policyId,
          agreed: agreed
        },
        { headers: getAuthHeader() }
      );
      return response.data;
    } catch (error) {
      console.error('Error signing policy:', error);
      throw error.response?.data || { message: 'Failed to sign policy' };
    }
  }
};

export default documentService;

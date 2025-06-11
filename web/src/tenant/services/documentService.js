import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import tenantAuthService from './tenantAuthService';

/**
 * Service for handling document operations
 */
const documentService = {
  /**
   * Get all documents for the authenticated tenant
   * @returns {Promise<Array>} Array of documents
   */
  async getDocuments() {
    try {
      const token = tenantAuthService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_BASE_URL}/documents`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching documents:', error);
      throw error.response?.data || { message: 'Failed to fetch documents' };
    }
  },

  /**
   * Get all documents for the authenticated tenant (v1)
   * @returns {Promise<Array>} Array of tenant documents
   */
  async getTenantDocuments() {
    try {
      const token = tenantAuthService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_BASE_URL}/v1/tenant/documents`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching tenant documents:', error);
      throw error.response?.data || { message: 'Failed to fetch tenant documents' };
    }
  },

  /**
   * Upload a new document
   * @param {FormData} formData - Document file and metadata
   * @returns {Promise<Object>} Upload response
   */
  async uploadDocument(formData) {
    try {
      const token = tenantAuthService.getToken();
      const config = { 
        headers: { 
          Authorization: `Bearer ${token}`,
          'Content-Type': 'multipart/form-data'
        } 
      };
      
      const response = await axios.post(`${API_BASE_URL}/documents`, formData, config);
      return response.data;
    } catch (error) {
      console.error('Error uploading document:', error);
      throw error.response?.data || { message: 'Failed to upload document' };
    }
  },

  /**
   * Download a document
   * @param {number} documentId - Document ID
   * @returns {Promise<Blob>} Document file
   */
  async downloadDocument(documentId) {
    try {
      const token = tenantAuthService.getToken();
      const config = { 
        headers: { Authorization: `Bearer ${token}` },
        responseType: 'blob'
      };
      
      const response = await axios.get(`${API_BASE_URL}/documents/${documentId}/download`, config);
      return response.data;
    } catch (error) {
      console.error('Error downloading document:', error);
      throw error.response?.data || { message: 'Failed to download document' };
    }
  },

  /**
   * Delete a document
   * @param {number} documentId - Document ID
   * @returns {Promise<Object>} Delete response
   */
  async deleteDocument(documentId) {
    try {
      const token = tenantAuthService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.delete(`${API_BASE_URL}/documents/${documentId}`, config);
      return response.data;
    } catch (error) {
      console.error('Error deleting document:', error);
      throw error.response?.data || { message: 'Failed to delete document' };
    }
  }
};

export default documentService;

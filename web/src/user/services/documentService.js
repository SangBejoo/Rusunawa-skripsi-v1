import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import authService from './authService';

const API_URL = `${API_BASE_URL}/v1/documents`;

/**
 * Service for handling document-related operations for admin
 */
const documentService = {
  /**
   * Get all documents with specified status
   * @param {string} status - Document status (pending, approved, rejected)
   * @returns {Promise<Object>} Documents data
   */
  getDocumentsByStatus: async (status) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/by-status/${status}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching ${status} documents:`, error);
      throw error.response?.data || { message: `Failed to fetch ${status} documents` };
    }
  },

  /**
   * Get pending documents that require approval
   * @returns {Promise<Object>} Pending documents data
   */
  getPendingDocuments: async () => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/pending`, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching pending documents:', error);
      throw error.response?.data || { message: 'Failed to fetch pending documents' };
    }
  },

  /**
   * Get a specific document by ID
   * @param {number} documentId - The document ID
   * @returns {Promise<Object>} Document data
   */
  getDocument: async (documentId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/${documentId}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching document ${documentId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch document' };
    }
  },

  /**
   * Review/approve a document
   * @param {number} documentId - The document ID
   * @param {Object} reviewData - Review data (status, notes)
   * @returns {Promise<Object>} Review response
   */
  reviewDocument: async (documentId, reviewData) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(
        `${API_URL}/${documentId}/review`,
        reviewData,
        config
      );
      
      return response.data;
    } catch (error) {
      console.error(`Error reviewing document ${documentId}:`, error);
      throw error.response?.data || { message: 'Failed to review document' };
    }
  },

  /**
   * Batch approve multiple documents
   * @param {Array<number>} documentIds - Array of document IDs to approve
   * @returns {Promise<Object>} Batch approval response
   */
  batchApproveDocuments: async (documentIds) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(
        `${API_URL}/batch-approve`,
        { document_ids: documentIds },
        config
      );
      
      return response.data;
    } catch (error) {
      console.error('Error batch approving documents:', error);
      throw error.response?.data || { message: 'Failed to batch approve documents' };
    }
  },

  /**
   * Get document image
   * @param {number} documentId - The document ID
   * @returns {Promise<Object>} Document image data
   */
  getDocumentImage: async (documentId) => {
    try {
      const token = authService.getToken();
      const config = { 
        headers: { Authorization: `Bearer ${token}` },
        responseType: 'arraybuffer'  // Important for image data
      };
      
      const response = await axios.get(`${API_URL}/${documentId}/image`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching image for document ${documentId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch document image' };
    }
  },

  /**
   * Get document thumbnail
   * @param {number} documentId - The document ID
   * @returns {Promise<Object>} Document thumbnail data
   */
  getDocumentThumbnail: async (documentId) => {
    try {
      const token = authService.getToken();
      const config = { 
        headers: { Authorization: `Bearer ${token}` },
        responseType: 'arraybuffer'  // Important for image data
      };
      
      const response = await axios.get(`${API_URL}/${documentId}/thumbnail`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching thumbnail for document ${documentId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch document thumbnail' };
    }
  }
};

export default documentService;

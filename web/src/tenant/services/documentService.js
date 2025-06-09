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
      const tenant = tenantAuthService.getCurrentTenant();
      if (!tenant || tenant.tenantId === undefined) {
        console.error("Authenticated tenant found, but tenantId is missing or undefined. Tenant object:", tenant);
        throw new Error('Authenticated tenant found, but tenant ID is missing');
      }
      
      console.log("Raw tenantId from tenantAuthService.getCurrentTenant():", tenant.tenantId, "(type:", typeof tenant.tenantId, ")");
      let cleanTenantId = String(tenant.tenantId).replace(/[^0-9]/g, '');
      if (String(tenant.tenantId) !== cleanTenantId) {
          console.warn(`tenantId for URL was sanitized from "${tenant.tenantId}" to "${cleanTenantId}"`);
      }
      if (!cleanTenantId) {
          console.error("tenantId became empty after sanitization. Original:", tenant.tenantId);
          throw new Error('Tenant ID is invalid after sanitization.');
      }
      console.log("Cleaned tenantId for URL:", cleanTenantId);

      const token = tenantAuthService.getToken();
      
      if (!documentData.fileObject || !(documentData.fileObject instanceof File)) {
        console.error("File object is missing or not a File instance", documentData.fileObject);
        throw new Error('File object is required for upload.');
      }

      // Helper function to convert file to base64
      const toBase64 = file => new Promise((resolve, reject) => {
        const reader = new FileReader();
        reader.readAsDataURL(file);
        reader.onload = () => resolve(reader.result.split(',')[1]); // Get only the base64 part
        reader.onerror = error => reject(error);
      });

      const base64Content = await toBase64(documentData.fileObject);

      let docTypeIdNumeric = 1; // Default
      if (typeof documentData.doc_type_id === 'number' && !isNaN(documentData.doc_type_id) && documentData.doc_type_id > 0) {
        docTypeIdNumeric = Math.floor(Math.abs(documentData.doc_type_id));
      } else {
        console.warn(`doc_type_id is not a valid number: ${documentData.doc_type_id}. Defaulting to 1.`);
      }
      
      const payload = {
        content: base64Content,
        description: documentData.description || "",
        doc_type_id: docTypeIdNumeric, // Ensure this is a number
        file_name: documentData.fileObject.name,
        file_type: documentData.fileObject.type,
        is_image: documentData.fileObject.type.startsWith('image/'),
        tenant_id: parseInt(cleanTenantId, 10) // Backend example includes tenant_id in body
      };

      console.log("Received documentData.doc_type_id in service:", documentData.doc_type_id, "Parsed as:", docTypeIdNumeric);
      console.log("Final JSON payload being sent (first 100 chars of content):", {
        ...payload,
        content: payload.content.substring(0, 100) + "..."
      });

      const config = { 
        headers: { 
          Authorization: `Bearer ${token}`,
          'Content-Type': 'application/json' // Set content type to JSON
        },
        timeout: 120000 // Increased timeout to 120 seconds for base64 upload
      };
      
      const targetUrl = `${API_BASE_URL}/v1/tenants/${cleanTenantId}/documents`;
      console.log(`Attempting to POST JSON to: ${targetUrl}`); 

      const response = await axios.post(
        targetUrl,
        payload, // Send JSON payload
        config
      );
      
      console.log("Document upload response from server:", response.data, "Status:", response.status);
      return response.data;
    } catch (error) {
      console.error('Error uploading document in service:', error);
      if (error.code === 'ECONNABORTED') {
        console.error('Upload request timed out.');
        throw { message: 'Upload request timed out. The server is taking too long to respond. Please check your connection or try a smaller file.' };
      }
      if (error.response) {
        console.error('Backend error details:', error.response.data);
        console.error('Backend error status:', error.response.status);
        console.error('Backend error headers:', error.response.headers);
        // SPECIFIC DEBUGGING NOTE FOR "invalid character '-' in numeric literal":
        // This error originates from the Go backend when it tries to parse a string as a number,
        // but the string contains a hyphen (or other non-numeric characters).
        // Frontend logs show doc_type_id and tenantId are sent as clean numbers.
        // The backend needs to be debugged to identify:
        // 1. Exactly WHICH field it's trying to parse as a number when this error occurs.
        // 2. The exact STRING VALUE of that field it's attempting to parse.
        // This will pinpoint the source of the malformed numeric string on the backend.
        throw error.response.data || { message: `Upload failed with status ${error.response.status}` };
      } else if (error.request) {
        console.error('No response received from server (documentService):', error.request);
        throw { message: 'No response from server. Check network connection or server status.' };
      } else {
        console.error('Error setting up request (documentService):', error.message);
        throw { message: `Request setup error: ${error.message}` };
      }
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

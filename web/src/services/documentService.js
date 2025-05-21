import api from './api';

const documentService = {
  uploadDocument: async (tenantId, documentData) => {
    try {
      // Use JSON format instead of FormData since the API endpoint expects JSON
      const payload = {
        tenant_id: tenantId,
        document_type: documentData.documentType,
        file_name: documentData.file.name,
        file_type: documentData.file.type,
        // Convert file to base64 string to send as bytes in JSON
        content: await fileToBase64(documentData.file),
        description: documentData.description || ''
      };
      
      const response = await api.post(`/v1/tenants/${tenantId}/documents`, payload);
      return response.data;
    } catch (error) {
      console.error("Upload error:", error);
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  getDocuments: async (tenantId, documentType, page = 1, limit = 10) => {
    try {
      let url = `/v1/tenants/${tenantId}/documents?page=${page}&limit=${limit}`;
      if (documentType) {
        url += `&document_type=${documentType}`;
      }
      
      const response = await api.get(url);
      
      // Keep the field mapping but remove logging
      if (response.data && Array.isArray(response.data.documents)) {
        response.data.documents = response.data.documents.map(doc => ({
          ...doc,
          id: doc.id || doc._id || doc.document_id || '',
          fileName: doc.fileName || doc.file_name || doc.name || 'Unknown Document',
          documentType: doc.documentType || doc.document_type || doc.type || 'Approval',
          createdAt: doc.createdAt || doc.created_at || new Date().toISOString(),
          status: doc.status || 'pending'
        }));
      }
      
      return response.data;
    } catch (error) {
      // Remove debug logging
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  getDocumentById: async (documentId) => {
    try {
      const response = await api.get(`/v1/documents/${documentId}/verify`);
      // Remove debug logging
      
      if (response.data && response.data.document) {
        return response.data;
      } else {
        throw new Error('Invalid document data received from server');
      }
    } catch (error) {
      // Remove debug logging
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  signPolicy: async (tenantId, policyData) => {
    try {
      const response = await api.post(`/v1/tenants/${tenantId}/policies/sign`, policyData);
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  }
};

// Helper function to convert File to base64
function fileToBase64(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.readAsDataURL(file);
    reader.onload = () => {
      // Get the base64 string by removing the data URL prefix
      let base64 = reader.result.split(',')[1];
      resolve(base64);
    };
    reader.onerror = error => reject(error);
  });
}

export default documentService;

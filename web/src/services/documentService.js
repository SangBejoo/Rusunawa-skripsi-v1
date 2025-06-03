import api from '../utils/api';

const documentService = {
  // Get document by ID
  async getDocument(documentId) {
    try {
      const response = await api.get(`/v1/documents/${documentId}`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching document ${documentId}:`, error);
      throw error;
    }
  },

  // Get tenant's documents
  async getTenantDocuments(tenantId, page = 1, limit = 10, documentType = null) {
    try {
      const params = { page, limit };
      if (documentType) {
        params.document_type = documentType;
      }
      
      const response = await api.get(`/v1/tenants/${tenantId}/documents`, { params });
      return response.data;
    } catch (error) {
      console.error(`Error fetching documents for tenant ${tenantId}:`, error);
      throw error;
    }
  },

  // Review document (approve/reject)
  async reviewDocument(documentId, adminId, status, notes) {
    try {
      const response = await api.post(`/v1/documents/${documentId}/review`, {
        admin_id: adminId,
        status: status, // 'approved' or 'rejected'
        notes: notes
      });
      return response.data;
    } catch (error) {
      console.error(`Error reviewing document ${documentId}:`, error);
      throw error;
    }
  },
  // Upload a document for a tenant
  async uploadDocument(tenantId, documentData, onProgress) {
    try {
      const response = await api.post(`/v1/tenants/${tenantId}/documents`, documentData, {
        headers: {
          'Content-Type': 'multipart/form-data'
        },
        // Add timeout and handling for large uploads
        timeout: 30000, // 30 seconds
        onUploadProgress: onProgress || (progressEvent => {
          const percentCompleted = Math.round((progressEvent.loaded * 100) / progressEvent.total);
          console.log(`Upload progress: ${percentCompleted}%`);
          // Could implement a progress bar UI in the future
        })
      });
      return response.data;
    } catch (error) {
      console.error(`Error uploading document for tenant ${tenantId}:`, error);
      
      // Provide more specific error messages based on error type
      if (error.response) {
        // The server responded with a status code outside the 2xx range
        if (error.response.status === 413) {
          throw new Error('The file is too large. Maximum file size is 5MB.');
        } else if (error.response.status === 415) {
          throw new Error('Unsupported file type. Please upload an image or document.');
        } else if (error.response.status === 400) {
          throw new Error(error.response.data.message || 'Invalid document data. Please check and try again.');
        } else if (error.response.status === 401 || error.response.status === 403) {
          throw new Error('You do not have permission to upload documents for this tenant.');
        } else {
          throw new Error(error.response.data.message || 'Server error occurred. Please try again later.');
        }
      } else if (error.request) {
        // The request was made but no response was received
        throw new Error('Network error. Please check your internet connection and try again.');
      } else {
        // Something else happened while setting up the request
        throw error;
      }
    }
  },  // Convert blob to base64
  async blobToBase64(blob) {
    return new Promise((resolve, reject) => {
      const reader = new FileReader();
      reader.onloadend = () => resolve(reader.result);
      reader.onerror = reject;
      reader.readAsDataURL(blob);
    });
  },
  
  // Helper function to determine document type label
  getDocumentTypeLabel(type) {
    const typeMap = {
      'identity_card': 'KTP/ID Card',
      'student_card': 'Kartu Mahasiswa',
      'family_card': 'Kartu Keluarga',
      'academic_proof': 'Bukti Akademik',
      'payment_proof': 'Bukti Pembayaran',
      'approval_letter': 'Surat Persetujuan',
      'certificate': 'Sertifikat',
      'photo': 'Foto',
      'other': 'Dokumen Lainnya'
    };
    
    return typeMap[type] || type;
  },
  
  // Helper function to get status badge color
  getStatusColor(status) {
    switch (status) {
      case 'approved': return 'green';
      case 'rejected': return 'red';
      case 'pending': return 'yellow';
      default: return 'gray';
    }
  }
};

export default documentService;

import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';

// Create axios instance for tenant-related API calls
const api = axios.create({
  baseURL: `${API_BASE_URL}/v1/tenants`,
  headers: {
    'Content-Type': 'application/json'
  }
});

/**
 * Get all tenants with optional filtering
 * @param {Object} params - Query parameters for filtering
 * @returns {Promise} - List of tenants
 */
const getTenants = async (params = {}) => {
  try {
    const response = await api.get('/', { params });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get tenant by ID
 * @param {number} id - Tenant ID
 * @returns {Promise} - Tenant details
 */
const getTenantById = async (id) => {
  try {
    const response = await api.get(`/${id}`);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Create new tenant
 * @param {Object} tenantData - Tenant data
 * @returns {Promise} - Created tenant data
 */
const createTenant = async (tenantData) => {
  try {
    const response = await api.post('/', tenantData);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Update tenant details
 * @param {number} id - Tenant ID
 * @param {Object} tenantData - Updated tenant data
 * @returns {Promise} - Updated tenant data
 */
const updateTenant = async (id, tenantData) => {
  try {
    const response = await api.put(`/${id}`, tenantData);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Delete tenant
 * @param {number} id - Tenant ID
 * @returns {Promise} - Deletion response
 */
const deleteTenant = async (id) => {
  try {
    const response = await api.delete(`/${id}`);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Get tenant documents
 * @param {number} tenantId - Tenant ID
 * @returns {Promise} - List of tenant's documents
 */
const getTenantDocuments = async (tenantId) => {
  try {
    const response = await api.get(`/${tenantId}/documents`);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Approve tenant document
 * @param {number} tenantId - Tenant ID
 * @param {number} documentId - Document ID
 * @param {string} comment - Optional approval comment
 * @returns {Promise} - Approval response
 */
const approveDocument = async (tenantId, documentId, comment = '') => {
  try {
    const response = await api.post(`/${tenantId}/documents/${documentId}/approve`, { comment });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Reject tenant document
 * @param {number} tenantId - Tenant ID
 * @param {number} documentId - Document ID
 * @param {string} reason - Rejection reason
 * @returns {Promise} - Rejection response
 */
const rejectDocument = async (tenantId, documentId, reason) => {
  try {
    const response = await api.post(`/${tenantId}/documents/${documentId}/reject`, { reason });
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

/**
 * Verify tenant
 * @param {number} tenantId - Tenant ID
 * @returns {Promise} - Verification response
 */
const verifyTenant = async (tenantId) => {
  try {
    const response = await api.post(`/${tenantId}/verify`);
    return response.data;
  } catch (error) {
    throw error.response ? error.response.data : error;
  }
};

const tenantService = {
  getTenants,
  getTenantById,
  createTenant,
  updateTenant,
  deleteTenant,
  getTenantDocuments,
  approveDocument,
  rejectDocument,
  verifyTenant
};

export default tenantService;

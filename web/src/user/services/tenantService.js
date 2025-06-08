import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import authService from './authService';

const API_URL = `${API_BASE_URL}/v1/tenants`;

/**
 * Service for handling tenant management operations from admin perspective
 */
const tenantService = {
  /**
   * Get a list of tenants with optional filtering
   * @param {Object} params - Query parameters for filtering
   * @returns {Promise<Object>} The tenants response
   */
  getTenants: async (params = {}) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` }, params };
      
      const response = await axios.get(API_URL, config);
      return response.data;
    } catch (error) {
      console.error('Error fetching tenants:', error);
      throw error.response?.data || { message: 'Failed to fetch tenants' };
    }
  },

  /**
   * Get a specific tenant by ID
   * @param {number} tenantId - The tenant ID
   * @returns {Promise<Object>} The tenant details
   */
  getTenant: async (tenantId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/${tenantId}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching tenant ${tenantId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch tenant details' };
    }
  },

  /**
   * Update a tenant
   * @param {number} tenantId - The tenant ID
   * @param {Object} tenantData - The updated tenant data
   * @returns {Promise<Object>} The updated tenant
   */
  updateTenant: async (tenantId, tenantData) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.put(`${API_URL}/${tenantId}`, tenantData, config);
      return response.data;
    } catch (error) {
      console.error(`Error updating tenant ${tenantId}:`, error);
      throw error.response?.data || { message: 'Failed to update tenant' };
    }
  },

  /**
   * Delete a tenant
   * @param {number} tenantId - The tenant ID
   * @returns {Promise<Object>} The deletion response
   */
  deleteTenant: async (tenantId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.delete(`${API_URL}/${tenantId}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error deleting tenant ${tenantId}:`, error);
      throw error.response?.data || { message: 'Failed to delete tenant' };
    }
  },

  /**
   * Get tenants by type
   * @param {string} tenantType - The tenant type (e.g., 'mahasiswa', 'non_mahasiswa')
   * @returns {Promise<Object>} Tenants of the specified type
   */
  getTenantsByType: async (tenantType) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/by-type/${tenantType}`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching tenants by type ${tenantType}:`, error);
      throw error.response?.data || { message: 'Failed to fetch tenants by type' };
    }
  },

  /**
   * Validate student information
   * @param {number} tenantId - The tenant ID
   * @param {Object} studentData - The student data to validate
   * @returns {Promise<Object>} Validation response
   */
  validateStudentInfo: async (tenantId, studentData) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.post(`${API_URL}/${tenantId}/validate-student`, studentData, config);
      return response.data;
    } catch (error) {
      console.error(`Error validating student info for tenant ${tenantId}:`, error);
      throw error.response?.data || { message: 'Failed to validate student information' };
    }
  },

  /**
   * Get tenant documents
   * @param {number} tenantId - The tenant ID
   * @returns {Promise<Object>} Tenant documents
   */
  getTenantDocuments: async (tenantId) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` } };
      
      const response = await axios.get(`${API_URL}/${tenantId}/documents`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching documents for tenant ${tenantId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch tenant documents' };
    }
  },

  /**
   * Get tenant bookings
   * @param {number} tenantId - The tenant ID
   * @param {Object} params - Query parameters
   * @returns {Promise<Object>} Tenant bookings
   */
  getTenantBookings: async (tenantId, params = {}) => {
    try {
      const token = authService.getToken();
      const config = { headers: { Authorization: `Bearer ${token}` }, params };
      
      const response = await axios.get(`${API_URL}/${tenantId}/bookings`, config);
      return response.data;
    } catch (error) {
      console.error(`Error fetching bookings for tenant ${tenantId}:`, error);
      throw error.response?.data || { message: 'Failed to fetch tenant bookings' };
    }
  }
};

export default tenantService;

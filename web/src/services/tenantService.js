import api from './api';

const tenantService = {
  getTenant: async (tenantId) => {
    try {
      const response = await api.get(`/v1/tenants/${tenantId}`);
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  getTenants: async (page = 1, limit = 10) => {
    try {
      const response = await api.get(`/v1/tenants?page=${page}&limit=${limit}`);
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  updateTenant: async (tenantId, tenantData) => {
    try {
      const response = await api.put(`/v1/tenants/${tenantId}`, tenantData);
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  },
  
  deleteTenant: async (tenantId) => {
    try {
      const response = await api.delete(`/v1/tenants/${tenantId}`);
      return response.data;
    } catch (error) {
      throw error.response?.data || { message: 'An unexpected error occurred', status: 'ERROR' };
    }
  }
};

export default tenantService;

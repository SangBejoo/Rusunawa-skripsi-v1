import api from '../utils/api';

const tenantService = {
  // Get all tenants (paginated)
  async getTenants(page = 1, limit = 10) {
    try {
      const response = await api.get('/v1/tenants', {
        params: { page, limit }
      });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Get a specific tenant
  async getTenant(tenantId) {
    try {
      const response = await api.get(`/v1/tenants/${tenantId}`);
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Create a new tenant
  async createTenant(tenantData) {
    try {
      const response = await api.post('/v1/tenant/auth/register', tenantData);
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Update a tenant
  async updateTenant(tenantId, tenantData) {
    try {
      const response = await api.put(`/v1/tenants/${tenantId}`, tenantData);
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Delete a tenant
  async deleteTenant(tenantId) {
    try {
      const response = await api.delete(`/v1/tenants/${tenantId}`);
      return response.data;
    } catch (error) {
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
      throw error;
    }
  },
  
  // Get tenant's bookings
  async getTenantBookings(tenantId, page = 1, limit = 10, status = null) {
    try {
      const params = { page, limit };
      if (status) {
        params.status = status;
      }
      
      const response = await api.get(`/v1/tenants/${tenantId}/bookings`, { params });
      return response.data;
    } catch (error) {
      throw error;
    }
  }
};

export default tenantService;

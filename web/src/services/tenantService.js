import api from '../utils/api';

const tenantService = {
  // Get all tenants (paginated)
  async getTenants(page = 1, limit = 10, search = '', tenantType = '') {
    try {
      const params = {
        page,
        limit,
        ...(search && { search }),
        ...(tenantType && { tenant_type: tenantType })
      };
      
      console.log("Requesting tenants with params:", params);
      
      const response = await api.get('/v1/tenants', { params });
      console.log("Raw API response for tenants:", response.data);
      
      // Check and log all tenant types for debugging
      if (response.data.tenants && Array.isArray(response.data.tenants)) {
        const typeStats = {};
        response.data.tenants.forEach(tenant => {
          const type = tenant.tenantType?.name || 'unknown';
          typeStats[type] = (typeStats[type] || 0) + 1;
        });
        console.log("Tenant types in response:", typeStats);
      }
      
      return {
        tenants: response.data.tenants || [],
        total_count: response.data.totalCount || response.data.total_count || 0,
        status: response.data.status
      };
    } catch (error) {
      console.error('Error fetching tenants:', error);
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

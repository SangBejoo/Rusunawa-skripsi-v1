import api from '../../utils/api';

const tenantAuthService = {
  async login(email, password) {
    try {
      const response = await api.post('/v1/tenant/auth/login', { email, password });
      return response.data;
    } catch (error) {
      console.error('Login error:', error.response || error);
      throw error.response?.data || error;
    }
  },

  async register(tenantData) {
    try {
      // Format data according to proto/schema expectations
      const formattedData = {
        email: tenantData.email,
        password: tenantData.password,
        name: tenantData.name,
        gender: tenantData.gender,
        phone: tenantData.phone || '',
        address: tenantData.address || '',
        // Convert latitude/longitude to numbers if they're strings
        home_latitude: typeof tenantData.home_latitude === 'string' ? 
          parseFloat(tenantData.home_latitude) : tenantData.home_latitude || 0,
        home_longitude: typeof tenantData.home_longitude === 'string' ? 
          parseFloat(tenantData.home_longitude) : tenantData.home_longitude || 0,
        nim: tenantData.nim || '',
        // Convert type_id to integer (proto expects int32)
        type_id: typeof tenantData.type_id === 'string' ? 
          parseInt(tenantData.type_id) : tenantData.type_id || 
          (tenantData.tenant_type === 'mahasiswa' ? 1 : 2)
      };
      
      const response = await api.post('/v1/tenant/auth/register', formattedData);
      
      // In development mode, auto-verify the email for testing purposes
      if (process.env.NODE_ENV === 'development') {
        console.log('Development mode: Auto-verifying email');
        // Generate a mock verification token
        const mockToken = btoa(tenantData.email);
        // Call the verifyEmail method with the mock token
        this.verifyEmail(mockToken).catch(err => console.warn('Auto-verification failed:', err));
      }
      
      return response.data;
    } catch (error) {
      console.error('Registration error:', error);
      throw error.response?.data || error;
    }
  },

  async verifyToken(token) {
    try {
      const response = await api.post('/v1/tenant/auth/verify-token', { token });
      return response.data;
    } catch (error) {
      console.error('Token verification error:', error.response || error);
      return { valid: false };
    }
  },

  async forgotPassword(email) {
    try {
      const response = await api.post('/v1/tenant/auth/forgot-password', { email });
      return response.data;
    } catch (error) {
      console.error('Forgot password error:', error.response || error);
      throw error.response?.data || error;
    }
  },

  async resetPassword(token, newPassword) {
    try {
      const response = await api.post('/v1/tenant/auth/reset-password', { 
        token, 
        new_password: newPassword 
      });
      return response.data;
    } catch (error) {
      console.error('Reset password error:', error.response || error);
      throw error.response?.data || error;
    }
  },

  async verifyEmail(token) {
    try {
      // Try to call the real endpoint first
      try {
        const response = await api.post('/v1/tenant/auth/verify-email', { token });
        return response.data;
      } catch (backendError) {
        // If in development and endpoint doesn't exist, mock the verification
        if (process.env.NODE_ENV === 'development') {
          console.warn('Email verification endpoint not found, using mock implementation');
          // Return a mock success response
          return {
            status: {
              status: 'success',
              message: 'Email verified successfully (development mock)'
            }
          };
        }
        throw backendError;
      }
    } catch (error) {
      console.error('Email verification error:', error.response || error);
      throw error.response?.data || error;
    }
  },

  async updateProfile(profileData) {
    try {
      const response = await api.put(`/v1/tenants/${profileData.tenant_id || profileData.id}`, profileData);
      return response.data;
    } catch (error) {
      console.error('Profile update error:', error.response || error);
      throw error.response?.data || error;
    }
  },

  async updateLocation(tenantId, lat, lng) {
    try {
      const response = await api.put(`/v1/tenants/${tenantId}/location`, {
        home_latitude: lat,
        home_longitude: lng
      });
      return response.data;
    } catch (error) {
      console.error('Location update error:', error.response || error);
      throw error.response?.data || error;
    }
  }
};

export default tenantAuthService;

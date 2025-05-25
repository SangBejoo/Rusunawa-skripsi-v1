import api from '../../utils/api';

const tenantAuthService = {
  // Login function
  async login(email, password) {
    try {
      const response = await api.post('/v1/tenant/auth/login', { email, password });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Registration function
  async register(tenantData) {
    try {
      const response = await api.post('/v1/tenant/auth/register', tenantData);
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Verify token function
  async verifyToken(token) {
    try {
      const response = await api.post('/v1/tenant/auth/verify-token', { token });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Forgot password function
  async forgotPassword(email) {
    try {
      const response = await api.post('/v1/tenant/auth/forgot-password', { email });
      return response.data;
    } catch (error) {
      throw error;
    }
  },

  // Reset password function
  async resetPassword(token, newPassword) {
    try {
      const response = await api.post('/v1/tenant/auth/reset-password', { 
        token, 
        new_password: newPassword 
      });
      return response.data;
    } catch (error) {
      throw error;
    }
  }
};

export default tenantAuthService;
